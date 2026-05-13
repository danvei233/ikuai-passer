package handler

import (
	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/response"
	"ikuaipasser/internal/service"
)

func (h *APIHandler) getXiaoheiAdminConfig(ctx *gin.Context) {
	response.OK(ctx, h.xiaoheiService.GetConfig())
}

func (h *APIHandler) updateXiaoheiAdminConfig(ctx *gin.Context) {
	req, err := bindJSON[dto.UpdateXiaoheiAdminConfigReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	timeoutSec := 15
	if req.TimeoutSec != nil {
		timeoutSec = *req.TimeoutSec
	}

	if err := h.xiaoheiService.UpdateConfig(service.UpdateXiaoheiAdminConfigReq{
		BaseURL:    req.BaseURL,
		APIKey:     req.APIKey,
		TimeoutSec: timeoutSec,
	}); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"updated": true})
}

func (h *APIHandler) testXiaoheiAdminConfig(ctx *gin.Context) {
	data, err := h.xiaoheiService.Test(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, data)
}

func (h *APIHandler) previewXiaoheiSync(ctx *gin.Context) {
	req, err := bindQuery[dto.XiaoheiPreviewQuery](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if req.Limit == 0 {
		req.Limit = 50
	}

	result, err := h.xiaoheiService.Preview(ctx.Request.Context(), service.XiaoheiSyncPreviewReq{
		Limit:        req.Limit,
		SyncServices: req.SyncServices,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, result)
}

func (h *APIHandler) syncXiaoheiData(ctx *gin.Context) {
	req := dto.SyncXiaoheiReq{}
	if ctx.Request.ContentLength > 0 {
		parsed, err := bindJSON[dto.SyncXiaoheiReq](ctx)
		if err != nil {
			handleError(ctx, err)
			return
		}
		req = *parsed
	}

	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	syncServices := false
	if req.SyncServices != nil {
		syncServices = *req.SyncServices
	}

	result, err := h.xiaoheiService.Sync(ctx.Request.Context(), service.XiaoheiSyncReq{
		Limit:        limit,
		SyncServices: syncServices,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, result)
}
