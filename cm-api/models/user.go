package models

type User struct {
	BaseModel
	Email    string `gorm:"not null"`
	Password string

	Projects []Project `gorm:"foreignKey:UserID"`
	Services []Service `gorm:"foreignKey:UserID"`
}

type UserSettings struct {
	BaseModel

	// User reference
	UserID uint  `gorm:"not null;uniqueIndex"`
	User   User  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// Settings
	LogRetention  int `gorm:"default:30"`  // Days to retain logs
	RevisionLimit int `gorm:"default:10"` // Maximum number of replicaset revisions to keep
}

// TableName specifies the table name for the UserSettings model
func (UserSettings) TableName() string {
	return "user_settings"
}

