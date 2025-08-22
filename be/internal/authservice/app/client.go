package app

import (
	"log"
	"token-golang/internal/authservice"
	"token-golang/internal/authservice/entity"
	"token-golang/pkg"

	"gorm.io/gorm"
)

type client struct {
	db *gorm.DB
}

func newClient() *client {
	db := pkg.ConnectDB(
		authservice.ENV.DB.Host,
		authservice.ENV.DB.Port,
		authservice.ENV.DB.User,
		authservice.ENV.DB.Password,
		authservice.ENV.DB.Name,
	)

	if err := db.AutoMigrate(&entity.User{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	return &client{
		db: db,
	}
}
