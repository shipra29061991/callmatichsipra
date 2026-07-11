package models

type PrivateKeyConfig struct {
	BaseModel

	// Owner (required)
	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Username   string `gorm:"size:100;not null;index"`
	PrivateKey string `gorm:"type:text;not null"`
}
