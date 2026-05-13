package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/response"
	"ikuaipasser/internal/service"
	"ikuaipasser/internal/support"
)

const AdminClaimsKey = "adminClaims"

func RequireAdmin(authService *service.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := strings.TrimSpace(ctx.GetHeader("Authorization"))
		if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
			response.Error(ctx, support.Unauthorized("未登录或登录状态已失效"))
			ctx.Abort()
			return
		}

		token := strings.TrimSpace(header[7:])
		claims, err := authService.ParseToken(token)
		if err != nil {
			response.Error(ctx, support.Unauthorized("未登录或登录状态已失效"))
			ctx.Abort()
			return
		}

		ctx.Set(AdminClaimsKey, claims)
		ctx.Next()
	}
}
