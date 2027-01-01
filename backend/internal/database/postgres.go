package database

import (
	"errors"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var ErrUnavailable = errors.New("PostgreSQL unavailable")

func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableAutomaticPing: true,
	})
}
