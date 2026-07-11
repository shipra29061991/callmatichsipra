package models

type OutputEndpoint struct {
	BaseModel

	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Name    string  `gorm:"size:120;not null"`
	Plugin  string  `gorm:"size:80;not null;index"`
	Enabled bool    `gorm:"not null;default:true"`
	Config  JSONMap `gorm:"type:json"`
}

func (OutputEndpoint) TableName() string {
	return "output_endpoints"
}
