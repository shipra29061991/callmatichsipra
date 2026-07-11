package models

type InstanceType struct {
	BaseModel

	// Resource specification
	CPU   string `gorm:"size:20;not null"` // e.g. "500m", "1", "2"
	RAM   string `gorm:"size:20;not null"` // e.g. "512Mi", "1Gi"
	Order int    `gorm:"not null;index"`   // display / sorting order
}
