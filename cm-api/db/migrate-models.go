package database

import (
	"cm-api/models"
	"log"

	"gorm.io/gorm"
)

func MigrateAll(db *gorm.DB) error {
	log.Println("Running database migrations...")

	err := db.Migrator().DropTable()

	if err != nil {
		panic(err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.CompanyUser{},
		&models.CompanyUserInvite{},
		&models.Environment{},
		&models.EnvironmentVariable{},
		&models.EnvironmentMapping{},
		&models.PrivateKeyConfig{},
		&models.InstanceType{},
		&models.Service{},
		&models.ServiceSettings{},
		&models.SourceRange{},
		&models.ServiceStatusEvent{},
		&models.KubernetesEvent{},
		&models.OAuthState{},
		&models.DBLock{},
		&models.GithubToken{},
		&models.GithubInstallation{},
		&models.Provider{},
		&models.RepositoryWebhook{},
		&models.ReplicaSet{},
		&models.UserSettings{},
		&models.NotificationDestination{},
		&models.NotificationOAuthState{},
		&models.OutputEndpoint{},
		&models.EmailVerification{},
		// add more models here as your app grows
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}
