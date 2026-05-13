package httpapi

import (
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/handler"
	"ikuaipasser/internal/service"
)

func NewRouter(deps *service.Dependencies) (*gin.Engine, error) {
	if err := dto.RegisterValidations(); err != nil {
		return nil, err
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
	}))

	authService := service.NewAuthService(deps)
	adminService := service.NewAdminService(deps)
	portMappingService := service.NewPortMappingService(deps)
	xiaoheiService := service.NewXiaoheiIntegrationService(deps)
	xiaoheiUserService := service.NewXiaoheiUserPortalService(deps)

	apiHandler := handler.NewAPIHandler(authService, adminService, portMappingService, xiaoheiService, xiaoheiUserService)
	apiHandler.Register(router)

	if _, err := os.Stat("frontend/dist/index.html"); err == nil {
		router.Static("/assets", "frontend/dist/assets")
		router.NoRoute(func(ctx *gin.Context) {
			if ctx.Request.Method == http.MethodGet {
				ctx.File("frontend/dist/index.html")
				return
			}
			ctx.Status(http.StatusNotFound)
		})
	}

	return router, nil
}
