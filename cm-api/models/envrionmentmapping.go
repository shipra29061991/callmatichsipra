package models

import "errors"

type MappingScope string

const (
	MappingScopeGlobal  MappingScope = "GLOBAL"
	MappingScopeProject MappingScope = "PROJECT"
	MappingScopeService MappingScope = "SERVICE"
)

type EnvironmentMapping struct {
	BaseModel

	EnvironmentID uint        `gorm:"not null;index"`
	Environment   Environment `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Scope MappingScope `gorm:"type:varchar(20);not null;index"`

	// Nullable depending on scope
	ProjectID *uint `gorm:"index"`
	ServiceID *uint `gorm:"index"`

	Cascaded int `gorm:"type:int;default:null"`

	// Optional relations (define Project / Service models if you want preload support)
	Project *Project `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	// Service *Service `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (m *EnvironmentMapping) Validate() error {
	switch m.Scope {
	case MappingScopeGlobal:
		if m.ProjectID != nil || m.ServiceID != nil {
			return errors.New("global mapping must not have project or service id")
		}
	case MappingScopeProject:
		if m.ProjectID == nil || m.ServiceID != nil {
			return errors.New("project mapping must have project_id only")
		}
	case MappingScopeService:
		if m.ServiceID == nil || m.ProjectID != nil {
			return errors.New("service mapping must have service_id only")
		}
	}
	return nil
}
