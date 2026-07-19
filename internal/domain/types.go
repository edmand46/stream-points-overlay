package domain

const (
	AppName          = "StreamPoints Overlay"
	DefaultPort      = 38427
	ConfigVersion    = 1
	TwitchScope      = "channel:read:redemptions"
	KeyringService   = "StreamPoints Overlay"
	KeyringTokenUser = "twitch_tokens"

	// DefaultTwitchClientID is a public Twitch application client used for
	// Device Code Flow when the user has not configured their own Client ID.
	DefaultTwitchClientID = "73fvyyxlzl8sjdqy57bvd2btrl05yk"
)

var (
	AppVersion = "0.1.4"
	RepoOwner  = "edmand46"
	RepoName   = "stream-points-overlay"
)

type AppState struct {
	Config       AppConfig     `json:"config"`
	Auth         AuthStatus    `json:"auth"`
	Twitch       TwitchStatus  `json:"twitch"`
	OverlayURL   string        `json:"overlayUrl"`
	DataDir      string        `json:"dataDir"`
	AssetsDir    string        `json:"assetsDir"`
	Version      string        `json:"version"`
	LastUpdate   *UpdateResult `json:"lastUpdate,omitempty"`
	LastError    string        `json:"lastError,omitempty"`
	Capabilities Capabilities  `json:"capabilities"`
}

type Capabilities struct {
	TwitchDeviceCode bool `json:"twitchDeviceCode"`
	KeyringTokens    bool `json:"keyringTokens"`
	LocalOverlay     bool `json:"localOverlay"`
	GitHubUpdates    bool `json:"githubUpdates"`
	TrayBackground   bool `json:"trayBackground"`
}

type AppConfig struct {
	Version                 int                   `json:"version"`
	OverlayPort             int                   `json:"overlayPort"`
	TwitchClientID          string                `json:"twitchClientId"`
	IncludePrereleaseUpdate bool                  `json:"includePrereleaseUpdates"`
	DefaultStyle            AlertStyle            `json:"defaultStyle"`
	RewardOverrides         map[string]AlertStyle `json:"rewardOverrides"`
	Assets                  []Asset               `json:"assets"`
}

type AlertStyle struct {
	TitleTemplate   string  `json:"titleTemplate"`
	ImageAssetID    string  `json:"imageAssetId"`
	SoundAssetID    string  `json:"soundAssetId"`
	Volume          float64 `json:"volume"`
	DurationMS      int     `json:"durationMs"`
	BackgroundColor string  `json:"backgroundColor"`
	TextColor       string  `json:"textColor"`
	AccentColor     string  `json:"accentColor"`
	Animation       string  `json:"animation"`
	ConfettiEnabled bool    `json:"confettiEnabled"`
	ConfettiMode    string  `json:"confettiMode"`
}

type Asset struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	MIME      string `json:"mime"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"createdAt"`
}

type AuthStatus struct {
	Connected       bool     `json:"connected"`
	UserID          string   `json:"userId"`
	UserLogin       string   `json:"userLogin"`
	DisplayName     string   `json:"displayName"`
	ExpiresAt       string   `json:"expiresAt"`
	Scopes          []string `json:"scopes"`
	Message         string   `json:"message"`
	NeedsClientID   bool     `json:"needsClientId"`
	NeedsDeviceAuth bool     `json:"needsDeviceAuth"`
}

type DeviceAuthSession struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationUri"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

type TwitchStatus struct {
	Connected   bool           `json:"connected"`
	SessionID   string         `json:"sessionId"`
	LastMessage string         `json:"lastMessage"`
	Rewards     []TwitchReward `json:"rewards"`
}

type TwitchReward struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Cost            int    `json:"cost"`
	Prompt          string `json:"prompt"`
	BackgroundColor string `json:"backgroundColor"`
	ImageURL        string `json:"imageUrl"`
}

type AlertEvent struct {
	ID          string     `json:"id"`
	UserLogin   string     `json:"userLogin"`
	UserID      string     `json:"userId"`
	UserColor   string     `json:"userColor"`
	RewardID    string     `json:"rewardId"`
	RewardTitle string     `json:"rewardTitle"`
	RewardCost  int        `json:"rewardCost"`
	RewardImage string     `json:"rewardImage"`
	Style       AlertStyle `json:"style"`
	CreatedAt   string     `json:"createdAt"`
}

type UpdateResult struct {
	Available    bool   `json:"available"`
	Current      string `json:"current"`
	Latest       string `json:"latest"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	InstallerURL string `json:"installerUrl"`
	PortableURL  string `json:"portableUrl"`
	ChecksumURL  string `json:"checksumUrl"`
	Prerelease   bool   `json:"prerelease"`
	PublishedAt  string `json:"publishedAt"`
	ReleaseNotes string `json:"releaseNotes"`
	Message      string `json:"message"`
	DownloadedTo string `json:"downloadedTo,omitempty"`
}
