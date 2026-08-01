package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/middleware"
	"ikuaipasser/internal/httpapi/response"
	"ikuaipasser/internal/service"
	"ikuaipasser/internal/support"
)

func init() {
	binding.EnableDecoderDisallowUnknownFields = true
}

type APIHandler struct {
	authService        *service.AuthService
	adminService       *service.AdminService
	portMappingService *service.PortMappingService
	xiaoheiService     *service.XiaoheiIntegrationService
	xiaoheiUserService *service.XiaoheiUserPortalService
	adminLoginLimiter  *support.LoginAttemptLimiter
	userLoginLimiter   *support.LoginAttemptLimiter
}

func NewAPIHandler(authService *service.AuthService, adminService *service.AdminService, portMappingService *service.PortMappingService, xiaoheiService *service.XiaoheiIntegrationService, xiaoheiUserService *service.XiaoheiUserPortalService) *APIHandler {
	return &APIHandler{
		authService:        authService,
		adminService:       adminService,
		portMappingService: portMappingService,
		xiaoheiService:     xiaoheiService,
		xiaoheiUserService: xiaoheiUserService,
		adminLoginLimiter:  support.NewLoginAttemptLimiter(8, 10*time.Minute, 15*time.Minute),
		userLoginLimiter:   support.NewLoginAttemptLimiter(8, 10*time.Minute, 15*time.Minute),
	}
}

func (h *APIHandler) Register(router *gin.Engine) {
	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	auth := router.Group("/api/auth")
	{
		auth.POST("/login", h.login)
		auth.GET("/me", middleware.RequireAdmin(h.authService), h.me)
	}

	admin := router.Group("/api/admin")
	admin.Use(middleware.RequireAdmin(h.authService))
	{
		admin.GET("/dashboard", h.dashboard)
		admin.PUT("/account", h.updateAccount)

		admin.GET("/ikuai-routers", h.listRouters)
		admin.POST("/ikuai-routers", h.createRouter)
		admin.GET("/ikuai-routers/:id", h.getRouter)
		admin.PUT("/ikuai-routers/:id", h.updateRouter)
		admin.DELETE("/ikuai-routers/:id", h.deleteRouter)
		admin.POST("/ikuai-routers/:id/test-login", h.testRouterLogin)
		admin.POST("/ikuai-routers/:id/relogin", h.testRouterLogin)
		admin.GET("/ikuai-routers/:id/status", h.routerStatus)

		admin.GET("/accelerate-ips", h.listAccelerateIPs)
		admin.POST("/accelerate-ips", h.createAccelerateIP)
		admin.GET("/accelerate-ips/:id", h.getAccelerateIP)
		admin.PUT("/accelerate-ips/:id", h.updateAccelerateIP)
		admin.DELETE("/accelerate-ips/:id", h.deleteAccelerateIP)

		admin.GET("/nodes", h.listNodes)
		admin.POST("/nodes", h.createNode)
		admin.GET("/nodes/:id", h.getNode)
		admin.PUT("/nodes/:id", h.updateNode)
		admin.DELETE("/nodes/:id", h.deleteNode)
		admin.GET("/nodes/:id/accelerate-ips", h.getNodeAccelerateIPs)
		admin.PUT("/nodes/:id/accelerate-ips", h.updateNodeAccelerateIPs)

		admin.GET("/instances", h.listInstances)
		admin.POST("/instances", h.createInstance)
		admin.GET("/instances/:id", h.getInstance)
		admin.PUT("/instances/:id", h.updateInstance)
		admin.DELETE("/instances/:id", h.deleteInstance)

		admin.GET("/service-records", h.listServiceRecords)
		admin.POST("/service-records", h.createServiceRecord)
		admin.GET("/service-records/:id", h.getServiceRecord)
		admin.PUT("/service-records/:id", h.updateServiceRecord)
		admin.DELETE("/service-records/:id", h.deleteServiceRecord)

		admin.POST("/port-mappings/rebuild", h.rebuildPortMappings)
		admin.POST("/port-mappings/sync", h.syncPortMappings)
		admin.GET("/port-mappings", h.listPortMappings)
		admin.POST("/port-mappings", h.createPortMapping)
		admin.GET("/port-mappings/:id", h.getPortMapping)
		admin.PUT("/port-mappings/:id", h.updatePortMapping)
		admin.DELETE("/port-mappings/:id", h.deletePortMapping)
		admin.POST("/port-mappings/:id/rebuild", h.rebuildPortMapping)
		admin.GET("/ports/suggest", h.suggestPorts)
		admin.GET("/integrations/xiaohei-admin", h.getXiaoheiAdminConfig)
		admin.PUT("/integrations/xiaohei-admin", h.updateXiaoheiAdminConfig)
		admin.POST("/integrations/xiaohei-admin/test", h.testXiaoheiAdminConfig)
		admin.GET("/integrations/xiaohei-admin/preview", h.previewXiaoheiSync)
		admin.POST("/integrations/xiaohei-admin/sync", h.syncXiaoheiData)
	}

	access := router.Group("/api/access")
	{
		access.GET("/nodes/:nodeId", h.accessByNode)
		access.GET("/instances/:instanceId", h.accessByInstance)
		access.GET("/services/:serviceRecordId", h.accessByServiceRecord)
	}

	user := router.Group("/api/user")
	{
		user.POST("/auth/login", h.userLogin)
		user.POST("/auth/logout", h.userLogout)
		user.GET("/me", h.userMe)
		user.GET("/overview", h.userOverview)
		user.GET("/ports/suggest", h.userSuggestPorts)
		user.POST("/accelerate-mappings", h.userCreateAccelerateMapping)
		user.PUT("/accelerate-mappings/:id", h.userUpdateAccelerateMapping)
		user.DELETE("/accelerate-mappings/:id", h.userDeleteAccelerateMapping)
	}
}

func bindJSON[T any](ctx *gin.Context) (*T, error) {
	var req T
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, support.BadRequest("参数校验失败", err.Error())
	}
	return &req, nil
}

func bindURI[T any](ctx *gin.Context) (*T, error) {
	var req T
	if err := ctx.ShouldBindUri(&req); err != nil {
		return nil, support.BadRequest("路径参数错误", err.Error())
	}
	return &req, nil
}

func bindQuery[T any](ctx *gin.Context) (*T, error) {
	var req T
	if err := ctx.ShouldBindQuery(&req); err != nil {
		return nil, support.BadRequest("查询参数错误", err.Error())
	}
	return &req, nil
}

func currentClaims(ctx *gin.Context) *support.AdminClaims {
	value, _ := ctx.Get(middleware.AdminClaimsKey)
	claims, _ := value.(*support.AdminClaims)
	return claims
}

func respondItems(ctx *gin.Context, items interface{}) {
	ctx.JSON(http.StatusOK, gin.H{"items": items})
}

func handleError(ctx *gin.Context, err error) {
	response.Error(ctx, err)
}

func parseID(ctx *gin.Context) (uint, error) {
	uri, err := bindURI[dto.IDURI](ctx)
	if err != nil {
		return 0, err
	}
	return uri.ID, nil
}

func loginLimitKey(ctx *gin.Context, scope string) string {
	ip := strings.TrimSpace(ctx.ClientIP())
	if ip == "" && ctx.Request != nil {
		ip = strings.TrimSpace(ctx.Request.RemoteAddr)
	}
	if ip == "" {
		ip = "unknown"
	}
	return scope + ":" + ip
}
