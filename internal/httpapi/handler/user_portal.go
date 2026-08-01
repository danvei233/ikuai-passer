package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/response"
	"ikuaipasser/internal/service"
	"ikuaipasser/internal/support"
)

func (h *APIHandler) userLogin(ctx *gin.Context) {
	limitKey := loginLimitKey(ctx, "user")
	if err := h.userLoginLimiter.Allow(limitKey); err != nil {
		handleError(ctx, err)
		return
	}

	req, err := bindJSON[service.XiaoheiUserLoginReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	result, err := h.xiaoheiUserService.Login(ctx.Request.Context(), *req)
	if err != nil {
		if limitErr := h.userLoginLimiter.RecordFailure(limitKey); limitErr != nil {
			handleError(ctx, limitErr)
			return
		}
		handleError(ctx, err)
		return
	}
	h.userLoginLimiter.Reset(limitKey)
	response.OK(ctx, result)
}

func (h *APIHandler) userLogout(ctx *gin.Context) {
	response.OK(ctx, gin.H{"ok": true})
}

func (h *APIHandler) userMe(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	user, err := h.xiaoheiUserService.Me(ctx.Request.Context(), token)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, user)
}

func (h *APIHandler) userOverview(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	data, err := h.xiaoheiUserService.Overview(ctx.Request.Context(), token)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, data)
}

func (h *APIHandler) userCreateAccelerateMapping(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindJSON[service.CreateUserAccelerateMappingReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	result, err := h.xiaoheiUserService.CreateAccelerateMapping(ctx.Request.Context(), token, *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.Created(ctx, result)
}

func (h *APIHandler) userUpdateAccelerateMapping(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindJSON[service.UpdateUserAccelerateMappingReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	result, err := h.xiaoheiUserService.UpdateAccelerateMapping(ctx.Request.Context(), token, id, *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, result)
}

func (h *APIHandler) userDeleteAccelerateMapping(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.xiaoheiUserService.DeleteAccelerateMapping(ctx.Request.Context(), token, id); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"ok": true})
}

func (h *APIHandler) userSuggestPorts(ctx *gin.Context) {
	token, err := userBearerToken(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindQuery[service.SuggestUserPortsReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	items, err := h.xiaoheiUserService.SuggestPorts(ctx.Request.Context(), token, *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"items": items})
}

func userBearerToken(ctx *gin.Context) (string, error) {
	header := strings.TrimSpace(ctx.GetHeader("Authorization"))
	if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return "", support.Unauthorized("请先登录")
	}
	token := strings.TrimSpace(header[7:])
	if token == "" {
		return "", support.Unauthorized("请先登录")
	}
	return token, nil
}
