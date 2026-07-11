package models

type SourceRange struct {
	BaseModel
	ServiceID uint   `gorm:"not null;index"`
	Range     string `gorm:"size:100;not null"`
}
