package models

type ServiceSettings struct {
	BaseModel

	ServiceID uint    `gorm:"not null;uniqueIndex"`
	Service   Service `gorm:"foreignKey:ServiceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	AutoScaling   bool `gorm:"not null;default:true"`
	AutoDeploy    bool `gorm:"not null;default:true"`
	PRPreviews    bool `gorm:"not null;default:false"`
	Notifications bool `gorm:"not null;default:true"`
}

func (ServiceSettings) TableName() string {
	return "service_settings"
}
