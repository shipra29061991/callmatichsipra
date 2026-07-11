package models

type Project struct {
	BaseModel

	UserID uint `gorm:"not null;uniqueIndex:idx_user_project_name"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Name string `gorm:"not null;uniqueIndex:idx_user_project_name"`

	Services []Service `gorm:"foreignKey:ProjectID"`
}
