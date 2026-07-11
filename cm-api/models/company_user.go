package models

type ProjectPermission string

const (
	ProjectPermissionView   ProjectPermission = "view"
	ProjectPermissionCreate ProjectPermission = "create"
	ProjectPermissionDeploy ProjectPermission = "deploy"
)

func (p ProjectPermission) Rank() int {
	switch p {
	case ProjectPermissionDeploy:
		return 3
	case ProjectPermissionCreate:
		return 2
	case ProjectPermissionView:
		return 1
	default:
		return 0
	}
}

func (p ProjectPermission) Allows(required ProjectPermission) bool {
	return p.Rank() >= required.Rank()
}

type CompanyUser struct {
	BaseModel

	ProjectID uint    `gorm:"not null;uniqueIndex:idx_company_user_project_user"`
	Project   Project `gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	UserID uint `gorm:"not null;uniqueIndex:idx_company_user_project_user"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Permission ProjectPermission `gorm:"type:varchar(20);not null"`
}

func (CompanyUser) TableName() string {
	return "company_users"
}
