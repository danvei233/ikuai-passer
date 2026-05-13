package service

import (
	"gorm.io/gorm"

	"ikuaipasser/internal/config"
	"ikuaipasser/internal/ikuai"
)

type Dependencies struct {
	ConfigManager *config.Manager
	DB            *gorm.DB
	IKuaiFactory  *ikuai.Factory
}

func NewDependencies(cfg *config.Manager, db *gorm.DB, ikuaiFactory *ikuai.Factory) *Dependencies {
	return &Dependencies{
		ConfigManager: cfg,
		DB:            db,
		IKuaiFactory:  ikuaiFactory,
	}
}
