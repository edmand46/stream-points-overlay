package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type OverlayServer struct {
	config   *ConfigService
	server   *http.Server
	upgrader websocket.Upgrader
	mu       sync.Mutex
	clients  map[*websocket.Conn]struct{}
	port     int
}

func NewOverlayServer(config *ConfigService) *OverlayServer {
	return &OverlayServer{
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

func (s *OverlayServer) Start(port int) error {
	if port == 0 {
		port = defaultPort
	}
	if s.server != nil && s.port == port {
		return nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/overlay", s.handleOverlay)
	mux.HandleFunc("/overlay/config", s.handleConfig)
	mux.HandleFunc("/overlay/events", s.handleEvents)
	mux.HandleFunc("/assets/", s.handleAsset)

	server := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}
	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	_ = s.Stop(context.Background())
	s.server = server
	s.port = port
	go func() {
		_ = server.Serve(ln)
	}()
	return nil
}

func (s *OverlayServer) Stop(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	err := s.server.Shutdown(ctx)
	s.server = nil
	s.port = 0
	return err
}

func (s *OverlayServer) URL() string {
	port := s.port
	if port == 0 {
		port = s.config.Config().OverlayPort
	}
	if port == 0 {
		port = defaultPort
	}
	return fmt.Sprintf("http://127.0.0.1:%d/overlay", port)
}

func (s *OverlayServer) Broadcast(event AlertEvent) {
	data, _ := json.Marshal(event)
	s.mu.Lock()
	defer s.mu.Unlock()
	for client := range s.clients {
		if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
			_ = client.Close()
			delete(s.clients, client)
		}
	}
}

func (s *OverlayServer) handleOverlay(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(overlayHTML))
}

func (s *OverlayServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.config.Config())
}

func (s *OverlayServer) handleEvents(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.mu.Lock()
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

func (s *OverlayServer) handleAsset(w http.ResponseWriter, r *http.Request) {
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

const overlayHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>StreamPoints Overlay</title>
  <style>
    html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; background: transparent; font-family: Inter, Segoe UI, Arial, sans-serif; }
    #stage { position: fixed; inset: 0; display: grid; place-items: center; pointer-events: none; }
    .alert { min-width: 420px; max-width: 760px; padding: 22px 28px; border-radius: 18px; display: grid; grid-template-columns: 112px 1fr; gap: 20px; align-items: center; transform: translateY(180px) scale(.92); opacity: 0; transition: transform .55s cubic-bezier(.2, .9, .2, 1), opacity .35s ease; box-shadow: 0 0 36px var(--accent), 0 20px 80px rgba(0,0,0,.28); }
    .alert.show { transform: translateY(0) scale(1); opacity: 1; }
    .alert img { width: 112px; height: 112px; object-fit: contain; border-radius: 12px; }
    .user { font-size: 42px; line-height: 1; margin: 0 0 10px; white-space: nowrap; }
    .reward { font-size: 28px; line-height: 1.08; margin: 0; white-space: nowrap; }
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
    let hideTimer;
    function assetUrl(id) { return id ? '/assets/' + encodeURIComponent(id) : ''; }
    function showAlert(event) {
      clearTimeout(hideTimer);
      stage.innerHTML = '';
      confetti.innerHTML = '';
      const style = event.style || {};
      const accent = style.confettiMode === 'user' && event.userColor ? event.userColor : (style.accentColor || '#7c3aed');
      const card = document.createElement('div');
      card.className = 'alert';
      card.style.background = style.backgroundColor || '#2e1263';
      card.style.color = style.textColor || '#ffffff';
      card.style.setProperty('--accent', accent);
      const img = document.createElement('img');
      img.src = assetUrl(style.imageAssetId) || event.rewardImage || 'https://static-cdn.jtvnw.net/community-goal-images/default-2.png';
      const copy = document.createElement('div');
      copy.innerHTML = '<p class="user"></p><p class="reward"></p>';
      copy.querySelector('.user').textContent = event.userLogin || 'viewer';
      copy.querySelector('.reward').textContent = event.rewardTitle || 'Channel points reward';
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
