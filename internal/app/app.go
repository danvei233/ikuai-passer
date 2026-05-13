package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ikuaipasser/internal/config"
	"ikuaipasser/internal/database"
	"ikuaipasser/internal/httpapi"
	"ikuaipasser/internal/ikuai"
	"ikuaipasser/internal/service"
)

type App struct {
	cfgManager  *config.Manager
	db          *gorm.DB
	router      *gin.Engine
	serviceDeps *service.Dependencies
}

func New() (*App, error) {
	cfgManager, err := config.LoadOrInit(config.DefaultPath())
	if err != nil {
		return nil, err
	}

	db, err := database.Open(cfgManager.Get())
	if err != nil {
		return nil, err
	}

	if err := database.Migrate(db); err != nil {
		return nil, err
	}

	deps := service.NewDependencies(cfgManager, db, ikuai.NewFactory(db))
	router, err := httpapi.NewRouter(deps)
	if err != nil {
		return nil, err
	}

	return &App{
		cfgManager:  cfgManager,
		db:          db,
		router:      router,
		serviceDeps: deps,
	}, nil
}

func (a *App) Router() *gin.Engine {
	return a.router
}

func (a *App) Address() string {
	return fmt.Sprintf(":%d", a.cfgManager.Get().ServerPort)
}
