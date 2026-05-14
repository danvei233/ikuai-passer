package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/response"
)

func (h *APIHandler) login(ctx *gin.Context) {
	limitKey := loginLimitKey(ctx, "admin")
	if err := h.adminLoginLimiter.Allow(limitKey); err != nil {
		handleError(ctx, err)
		return
	}

	req, err := bindJSON[dto.AuthLoginReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	token, err := h.authService.Login(ctx.Request.Context(), *req)
	if err != nil {
		if limitErr := h.adminLoginLimiter.RecordFailure(limitKey); limitErr != nil {
			handleError(ctx, limitErr)
			return
		}
		handleError(ctx, err)
		return
	}
	h.adminLoginLimiter.Reset(limitKey)

	ctx.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "ok",
		"data": gin.H{
			"token": token,
		},
	})
}

func (h *APIHandler) me(ctx *gin.Context) {
	claims := currentClaims(ctx)
	response.OK(ctx, gin.H{
		"username": claims.Username,
	})
}

func (h *APIHandler) updateAccount(ctx *gin.Context) {
	req, err := bindJSON[dto.UpdateAdminAccountReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.authService.UpdateAdminAccount(ctx.Request.Context(), *req); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"updated": true})
}
