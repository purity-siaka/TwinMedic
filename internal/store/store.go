package store

import (
	"errors"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"twinmedic/internal/config"
	"twinmedic/internal/models"
)

func Open(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&models.User{}, &models.Patient{}, &models.Appointment{}, &models.Invoice{}); err != nil {
		return nil, err
	}
	return db, nil
}

func BootstrapAdmin(db *gorm.DB, cfg config.Config) error {
	var existing models.User
	err := db.Where("email = ?", strings.ToLower(strings.TrimSpace(cfg.AdminEmail))).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	user := models.User{
		Name: strings.TrimSpace(cfg.AdminName), Email: strings.ToLower(strings.TrimSpace(cfg.AdminEmail)),
		Role: "admin", Active: true,
	}
	if err := user.SetPassword(cfg.AdminPass); err != nil {
		return err
	}
	return db.Create(&user).Error
}
