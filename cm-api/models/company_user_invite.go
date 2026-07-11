package models

import "time"

type CompanyUserInvite struct {
	BaseModel

	ProjectID uint    `gorm:"not null;index"`
	Project   Project `gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Email      string            `gorm:"not null;index"`
	Permission ProjectPermission `gorm:"type:varchar(20);not null"`
	Token      string            `gorm:"not null;uniqueIndex"`
	ExpiresAt  time.Time         `gorm:"not null;index"`
	AcceptedAt *time.Time

	CreatedByUserID uint `gorm:"not null;index"`
	CreatedByUser   User `gorm:"foreignKey:CreatedByUserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (CompanyUserInvite) TableName() string {
	return "company_user_invites"
}
