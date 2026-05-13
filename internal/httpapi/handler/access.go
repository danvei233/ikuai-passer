package handler

import (
	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
)

func (h *APIHandler) accessByNode(ctx *gin.Context) {
	uri, err := bindURI[dto.NodeIDURI](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	items, err := h.portMappingService.AccessByNode(ctx.Request.Context(), uri.NodeID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	respondItems(ctx, items)
}

func (h *APIHandler) accessByInstance(ctx *gin.Context) {
	uri, err := bindURI[dto.InstanceIDURI](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	items, err := h.portMappingService.AccessByInstance(ctx.Request.Context(), uri.InstanceID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	respondItems(ctx, items)
}

func (h *APIHandler) accessByServiceRecord(ctx *gin.Context) {
	uri, err := bindURI[dto.ServiceRecordIDURI](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	items, err := h.portMappingService.AccessByServiceRecord(ctx.Request.Context(), uri.ServiceRecordID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	respondItems(ctx, items)
}
