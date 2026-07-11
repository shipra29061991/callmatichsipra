package models

type Environment struct {
	BaseModel

	// Owner (required)
	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Name string `gorm:"size:100;not null;index"`

	Variables []EnvironmentVariable `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
