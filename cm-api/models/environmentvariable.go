package models

type EnvironmentVariable struct {
	BaseModel
	EnvironmentID uint   `gorm:"not null;index"`
	Key           string `gorm:"size:100;not null"`
	Value         string `gorm:"type:text"`
	IsSecret      bool   `gorm:"default:false"`

	// Optional back-reference
	Environment Environment `gorm:"foreignKey:EnvironmentID"`
}
