package db

import (
	"path/filepath"

	"backend/internal/models"
	"backend/internal/utils"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitSQLite(dbPath string) (*gorm.DB, error) {
	if dbPath == "" {
		dbPath = "data/.db"
	}
	dbPath = filepath.Clean(dbPath)
	database, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := database.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.PostThumb{},
		&models.PostFavour{},
		&models.Question{},
		&models.QuestionSubmit{},
	); err != nil {
		return nil, err
	}

	if err := initDefaultAdmin(database); err != nil {
		return nil, err
	}

	return database, nil
}

func initDefaultAdmin(database *gorm.DB) error {
	var count int64
	database.Model(&models.User{}).Count(&count)

	if count == 0 {
		hashedPassword, err := utils.HashPassword("admin")
		if err != nil {
			return err
		}

		admin := models.User{
			UserAccount:  "admin",
			UserEmail:    "admin@test.com",
			UserPassword: hashedPassword,
			UserName:     "Administrator",
			UserRole:     "admin",
		}

		if err := database.Create(&admin).Error; err != nil {
			return err
		}
	}

	return nil
}
