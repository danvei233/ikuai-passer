package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/response"
)

func (h *APIHandler) listPortMappings(ctx *gin.Context) {
	items, err := h.portMappingService.List(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"items": items})
}

func (h *APIHandler) createPortMapping(ctx *gin.Context) {
	req, err := bindJSON[dto.CreatePortMappingReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, accessAddress, err := h.portMappingService.Create(ctx.Request.Context(), *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"code":    http.StatusCreated,
		"message": "created",
		"data": gin.H{
			"item":           item,
			"access_address": accessAddress,
		},
	})
}

func (h *APIHandler) getPortMapping(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, err := h.portMappingService.Get(ctx.Request.Context(), id)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, item)
}

func (h *APIHandler) updatePortMapping(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindJSON[dto.UpdatePortMappingReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, accessAddress, err := h.portMappingService.Update(ctx.Request.Context(), id, *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{
		"item":           item,
		"access_address": accessAddress,
	})
}

func (h *APIHandler) deletePortMapping(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.portMappingService.Delete(ctx.Request.Context(), id); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"deleted": true})
}

func (h *APIHandler) rebuildPortMapping(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.portMappingService.RebuildOne(ctx.Request.Context(), id); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"rebuilt": true})
}

func (h *APIHandler) rebuildPortMappings(ctx *gin.Context) {
	req := dto.RebuildPortMappingsReq{}
	if ctx.Request.ContentLength > 0 {
		parsed, err := bindJSON[dto.RebuildPortMappingsReq](ctx)
		if err != nil {
			handleError(ctx, err)
			return
		}
		req = *parsed
	}
	result, err := h.portMappingService.Rebuild(ctx.Request.Context(), req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, result)
}

func (h *APIHandler) syncPortMappings(ctx *gin.Context) {
	req := dto.SyncPortMappingsReq{}
	if ctx.Request.ContentLength > 0 {
		parsed, err := bindJSON[dto.SyncPortMappingsReq](ctx)
		if err != nil {
			handleError(ctx, err)
			return
		}
		req = *parsed
	}
	result, err := h.portMappingService.Sync(ctx.Request.Context(), req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, result)
}

func (h *APIHandler) suggestPorts(ctx *gin.Context) {
	req, err := bindQuery[dto.SuggestPortsQuery](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if req.Count == 0 {
		req.Count = 5
	}
	ports, err := h.portMappingService.SuggestPortsFromQuery(ctx.Request.Context(), *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"items": ports})
}
