package models

import "time"

type NotificationApp string
type NotificationAuthMode string

const (
	NotificationAuthModeOAuth    NotificationAuthMode = "oauth"
	NotificationAuthModeWebhook  NotificationAuthMode = "webhook"
	NotificationAuthModeBasic    NotificationAuthMode = "basic"
	NotificationAuthModeBearer   NotificationAuthMode = "bearer"
	NotificationAuthModeBotToken NotificationAuthMode = "bot_token"
)

const (
	NotificationAppEmail       NotificationApp = "email"
	NotificationAppSlack       NotificationApp = "slack"
	NotificationAppTeams       NotificationApp = "microsoft_teams"
	NotificationAppGoogleChat  NotificationApp = "google_chat"
	NotificationAppDiscord     NotificationApp = "discord"
	NotificationAppMattermost  NotificationApp = "mattermost"
	NotificationAppZulip       NotificationApp = "zulip"
	NotificationAppRocketChat  NotificationApp = "rocket_chat"
	NotificationAppElement     NotificationApp = "element"
	NotificationAppTwist       NotificationApp = "twist"
	NotificationAppChanty      NotificationApp = "chanty"
	NotificationAppPumble      NotificationApp = "pumble"
	NotificationAppRyver       NotificationApp = "ryver"
	NotificationAppZohoCliq    NotificationApp = "zoho_cliq"
	NotificationAppClickUp     NotificationApp = "clickup"
	NotificationAppFlock       NotificationApp = "flock"
	NotificationAppClariti     NotificationApp = "clariti"
	NotificationAppWire        NotificationApp = "wire"
	NotificationAppExoPlatform NotificationApp = "exo_platform"
	NotificationAppZenzap      NotificationApp = "zenzap"
)

func AllNotificationApps() []NotificationApp {
	return []NotificationApp{
		NotificationAppEmail,
		NotificationAppSlack,
		NotificationAppTeams,
		NotificationAppGoogleChat,
		NotificationAppDiscord,
		NotificationAppMattermost,
		NotificationAppZulip,
		NotificationAppRocketChat,
		NotificationAppElement,
		NotificationAppTwist,
		NotificationAppChanty,
		NotificationAppPumble,
		NotificationAppRyver,
		NotificationAppZohoCliq,
		NotificationAppClickUp,
		NotificationAppFlock,
		NotificationAppClariti,
		NotificationAppWire,
		NotificationAppExoPlatform,
		NotificationAppZenzap,
	}
}

func (a NotificationApp) IsValid() bool {
	for _, item := range AllNotificationApps() {
		if item == a {
			return true
		}
	}
	return false
}

type NotificationDestination struct {
	BaseModel

	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	App      NotificationApp      `gorm:"size:50;not null;index"`
	Name     string               `gorm:"size:100;not null"`
	Enabled  bool                 `gorm:"not null;default:true"`
	AuthMode NotificationAuthMode `gorm:"size:30;not null;default:'webhook'"`

	WebhookURL        string `gorm:"size:2000"`
	AuthUsername      string `gorm:"size:255"`
	AuthToken         string `gorm:"type:text"`
	OAuthClientID     string `gorm:"size:255"`
	OAuthClientSecret string `gorm:"type:text"`
	OAuthAuthURL      string `gorm:"size:2000"`
	OAuthTokenURL     string `gorm:"size:2000"`
	OAuthScopes       string `gorm:"type:text"`
	OAuthAccessToken  string `gorm:"type:text"`
	OAuthRefreshToken string `gorm:"type:text"`
	OAuthTokenType    string `gorm:"size:50"`
	OAuthExpiresAt    *time.Time
	Config            JSONMap `gorm:"type:json"`
}

func (NotificationDestination) TableName() string {
	return "notification_destinations"
}
