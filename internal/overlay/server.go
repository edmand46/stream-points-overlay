package overlay

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"StreamPointsOverlay/internal/domain"

	"github.com/gorilla/websocket"
)

// overlayFonts serves the same self-hosted Nunito files the desktop app uses,
// so the standalone /overlay page (loaded directly by OBS, outside the Vite
// build) renders with the identical typeface instead of a system fallback.
//
//go:embed fonts/*.woff2
var overlayFonts embed.FS

const websocketWriteTimeout = 2 * time.Second

type ConfigProvider interface {
	Config() domain.AppConfig
	FindAsset(id string) (domain.Asset, bool)
}

type Server struct {
	config     ConfigProvider
	lifecycle  sync.Mutex
	server     *http.Server
	upgrader   websocket.Upgrader
	mu         sync.Mutex
	clients    map[*websocket.Conn]struct{}
	port       int
	stopping   bool
	generation uint64
}

func NewServer(config ConfigProvider) *Server {
	return &Server{
		config:  config,
		clients: map[*websocket.Conn]struct{}{},
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return sameLocalWebSocketOrigin(r)
			},
		},
	}
}

func sameLocalWebSocketOrigin(r *http.Request) bool {
	if !isLocalHost(r.Host) {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return isLocalHost(parsed.Host) && strings.EqualFold(parsed.Host, r.Host)
}

func isLocalHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) Start(port int) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	if port == 0 {
		port = domain.DefaultPort
	}
	if s.server != nil && s.port == port {
		return nil
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	_ = s.stopLocked(context.Background())
	s.mu.Lock()
	s.stopping = false
	s.generation++
	generation := s.generation
	s.mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/overlay", s.handleOverlay)
	mux.HandleFunc("/overlay/config", s.handleConfig)
	mux.HandleFunc("/overlay/events", func(w http.ResponseWriter, r *http.Request) {
		s.handleEvents(generation, w, r)
	})
	mux.HandleFunc("/overlay/fonts/", s.handleFont)
	mux.HandleFunc("/assets/", s.handleAsset)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}
	s.server = server
	s.port = port
	go func() {
		_ = server.Serve(ln)
	}()
	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	return s.stopLocked(ctx)
}

func (s *Server) stopLocked(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	server := s.server
	s.mu.Lock()
	s.stopping = true
	s.generation++
	s.mu.Unlock()
	err := server.Shutdown(ctx)
	s.mu.Lock()
	for client := range s.clients {
		_ = client.Close()
		delete(s.clients, client)
	}
	s.mu.Unlock()
	s.server = nil
	s.port = 0
	return err
}

func (s *Server) URL() string {
	s.lifecycle.Lock()
	port := s.port
	s.lifecycle.Unlock()
	if port == 0 {
		port = s.config.Config().OverlayPort
	}
	if port == 0 {
		port = domain.DefaultPort
	}
	return fmt.Sprintf("http://127.0.0.1:%d/overlay", port)
}

func (s *Server) Broadcast(event domain.AlertEvent) {
	data, _ := json.Marshal(event)
	s.mu.Lock()
	defer s.mu.Unlock()
	for client := range s.clients {
		if err := client.SetWriteDeadline(time.Now().Add(websocketWriteTimeout)); err != nil {
			_ = client.Close()
			delete(s.clients, client)
			continue
		}
		if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
			_ = client.Close()
			delete(s.clients, client)
		}
	}
}

func (s *Server) handleOverlay(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(overlayHTML))
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.config.Config())
}

func (s *Server) handleEvents(generation uint64, w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.mu.Lock()
	if s.stopping || generation != s.generation {
		s.mu.Unlock()
		_ = conn.Close()
		return
	}
	s.clients[conn] = struct{}{}
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			delete(s.clients, conn)
			s.mu.Unlock()
			_ = conn.Close()
		}()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}

func (s *Server) handleFont(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.URL.Path)
	data, err := overlayFonts.ReadFile("fonts/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(data)
}

func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request) {
	id := filepath.Base(r.URL.Path)
	asset, ok := s.config.FindAsset(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if asset.MIME != "" {
		w.Header().Set("Content-Type", asset.MIME)
	}
	http.ServeFile(w, r, asset.Path)
}

// overlayHTML is the exact page OBS loads as a browser source. It is also
// embedded directly into the desktop app's Live Preview via an <iframe>, so
// this markup/CSS/JS is the single source of truth for "what an alert looks
// like" - keep its palette in sync with frontend/src/styles/tokens.css by hand,
// the two documents cannot literally share a stylesheet.
const overlayHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>StreamPoints Overlay</title>
  <style>
    @font-face { font-family: 'Nunito'; font-style: normal; font-weight: 400; src: url('/overlay/fonts/nunito-v16-latin-regular.woff2') format('woff2'); }
    @font-face { font-family: 'Nunito'; font-style: normal; font-weight: 600; src: url('/overlay/fonts/nunito-latin-600.woff2') format('woff2'); }
    @font-face { font-family: 'Nunito'; font-style: normal; font-weight: 700; src: url('/overlay/fonts/nunito-latin-700.woff2') format('woff2'); }
    @font-face { font-family: 'Nunito'; font-style: normal; font-weight: 800; src: url('/overlay/fonts/nunito-latin-800.woff2') format('woff2'); }
    :root { --ease-out: cubic-bezier(.2, .9, .2, 1); --ease-back: cubic-bezier(.34, 1.56, .64, 1); }
    html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; background: transparent; font-family: 'Nunito', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
    #stage { position: fixed; inset: 0; display: grid; place-items: center; pointer-events: none; }
    .alert { min-width: 420px; max-width: 760px; padding: 22px 28px; border-radius: 22px; display: grid; grid-template-columns: 112px 1fr; gap: 20px; align-items: center; opacity: 0; transition: opacity .35s ease; box-shadow: 0 0 24px var(--accent), 0 24px 64px rgba(0,0,0,.48); }
    .alert.show { opacity: 1; }
    .alert.anim-pop { transform: translateY(180px) scale(.92); transition: transform .55s var(--ease-out), opacity .35s ease; }
    .alert.anim-pop.show { transform: translateY(0) scale(1); }
    .alert.anim-slide { transform: translateX(-160px) rotate(-2deg); transition: transform .5s var(--ease-out), opacity .35s ease; }
    .alert.anim-slide.show { transform: translateX(0) rotate(0deg); }
    .alert.anim-snap { transform: scale(.5) rotate(-8deg); transition: transform .38s var(--ease-back), opacity .35s ease; }
    .alert.anim-snap.show { transform: scale(1) rotate(0deg); }
    .alert img { width: 112px; height: 112px; object-fit: contain; border-radius: 16px; background: rgba(0,0,0,.18); }
    .line { margin: 0; font-size: 22px; font-weight: 700; line-height: 1.4; overflow-wrap: anywhere; }
    .line .who { font-size: 30px; font-weight: 800; }
    .line .cost { opacity: .72; font-weight: 700; }
    .confetti { position: fixed; inset: 0; pointer-events: none; overflow: hidden; }
    .piece { position: absolute; width: 14px; height: 20px; top: -30px; background: var(--accent); opacity: .9; animation: fall 4.4s linear forwards; clip-path: polygon(50% 0, 100% 80%, 0 100%); }
    @keyframes fall { to { transform: translateY(110vh) rotate(540deg); opacity: 0; } }
  </style>
</head>
<body>
  <div id="stage"></div>
  <div id="confetti" class="confetti"></div>
  <script>
    const stage = document.getElementById('stage');
    const confetti = document.getElementById('confetti');
    const ANIMATIONS = ['pop', 'slide', 'snap'];
    let hideTimer;
    function assetUrl(id) { return id ? '/assets/' + encodeURIComponent(id) : ''; }
    function renderTemplate(template, tokens) {
      const frag = document.createDocumentFragment();
      const parts = String(template || '').split(/(\{user\}|\{reward\}|\{cost\})/g);
      parts.forEach((part) => {
        if (part === '{user}' || part === '{reward}' || part === '{cost}') {
          const span = document.createElement('span');
          span.className = part === '{user}' ? 'who' : part === '{reward}' ? 'what' : 'cost';
          span.textContent = tokens[part.slice(1, -1)];
          frag.append(span);
        } else if (part) {
          frag.append(document.createTextNode(part));
        }
      });
      return frag;
    }
    function showAlert(event) {
      clearTimeout(hideTimer);
      stage.innerHTML = '';
      confetti.innerHTML = '';
      const style = event.style || {};
      const accent = style.confettiMode === 'user' && event.userColor ? event.userColor : (style.accentColor || '#9146ff');
      const anim = ANIMATIONS.indexOf(style.animation) !== -1 ? style.animation : 'pop';
      const card = document.createElement('div');
      card.className = 'alert anim-' + anim;
      card.style.background = style.backgroundColor || '#1a1a22';
      card.style.color = style.textColor || '#ffffff';
      card.style.setProperty('--accent', accent);
      const img = document.createElement('img');
      img.src = assetUrl(style.imageAssetId) || event.rewardImage || 'https://static-cdn.jtvnw.net/community-goal-images/default-2.png';
      const copy = document.createElement('div');
      const line = document.createElement('p');
      line.className = 'line';
      line.append(renderTemplate(style.titleTemplate || '{user} redeemed {reward}', {
        user: event.userLogin || 'viewer',
        reward: event.rewardTitle || 'Channel points reward',
        cost: event.rewardCost ? (event.rewardCost + ' pts') : ''
      }));
      copy.append(line);
      card.append(img, copy);
      stage.append(card);
      requestAnimationFrame(() => card.classList.add('show'));
      if (style.soundAssetId) {
        const audio = new Audio(assetUrl(style.soundAssetId));
        audio.volume = Math.max(0, Math.min(1, style.volume || .6));
        audio.play().catch(() => {});
      }
      if (style.confettiEnabled !== false) {
        for (let i = 0; i < 54; i++) {
          const piece = document.createElement('div');
          piece.className = 'piece';
          piece.style.left = Math.random() * 100 + 'vw';
          piece.style.background = accent;
          piece.style.animationDuration = (3.2 + Math.random() * 2.6) + 's';
          piece.style.animationDelay = (Math.random() * .45) + 's';
          confetti.append(piece);
        }
      }
      hideTimer = setTimeout(() => card.classList.remove('show'), style.durationMs || 8000);
    }
    function connect() {
      const ws = new WebSocket((location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + '/overlay/events');
      ws.onmessage = (message) => showAlert(JSON.parse(message.data));
      ws.onclose = () => setTimeout(connect, 1500);
    }
    connect();
  </script>
</body>
</html>`
