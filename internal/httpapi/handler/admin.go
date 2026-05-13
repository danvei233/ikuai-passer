package handler

import "context"

import (
	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/httpapi/response"
)

func (h *APIHandler) dashboard(ctx *gin.Context) {
	data, err := h.adminService.DashboardSummary(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, data)
}

func (h *APIHandler) listRouters(ctx *gin.Context)       { list(ctx, h.adminService.ListRouters) }
func (h *APIHandler) listAccelerateIPs(ctx *gin.Context) { list(ctx, h.adminService.ListAccelerateIPs) }
func (h *APIHandler) listNodes(ctx *gin.Context)         { list(ctx, h.adminService.ListNodes) }
func (h *APIHandler) listInstances(ctx *gin.Context)     { list(ctx, h.adminService.ListInstances) }
func (h *APIHandler) listServiceRecords(ctx *gin.Context) {
	list(ctx, h.adminService.ListServiceRecords)
}

func (h *APIHandler) createRouter(ctx *gin.Context) { create(ctx, h.adminService.CreateRouter) }
func (h *APIHandler) createAccelerateIP(ctx *gin.Context) {
	create(ctx, h.adminService.CreateAccelerateIP)
}
func (h *APIHandler) createNode(ctx *gin.Context)     { create(ctx, h.adminService.CreateNode) }
func (h *APIHandler) createInstance(ctx *gin.Context) { create(ctx, h.adminService.CreateInstance) }
func (h *APIHandler) createServiceRecord(ctx *gin.Context) {
	create(ctx, h.adminService.CreateServiceRecord)
}

func (h *APIHandler) getRouter(ctx *gin.Context)       { getByID(ctx, h.adminService.GetRouter) }
func (h *APIHandler) getAccelerateIP(ctx *gin.Context) { getByID(ctx, h.adminService.GetAccelerateIP) }
func (h *APIHandler) getNode(ctx *gin.Context)         { getByID(ctx, h.adminService.GetNode) }
func (h *APIHandler) getInstance(ctx *gin.Context)     { getByID(ctx, h.adminService.GetInstance) }
func (h *APIHandler) getServiceRecord(ctx *gin.Context) {
	getByID(ctx, h.adminService.GetServiceRecord)
}

func (h *APIHandler) updateRouter(ctx *gin.Context) { update(ctx, h.adminService.UpdateRouter) }
func (h *APIHandler) updateAccelerateIP(ctx *gin.Context) {
	update(ctx, h.adminService.UpdateAccelerateIP)
}
func (h *APIHandler) updateNode(ctx *gin.Context)     { update(ctx, h.adminService.UpdateNode) }
func (h *APIHandler) updateInstance(ctx *gin.Context) { update(ctx, h.adminService.UpdateInstance) }
func (h *APIHandler) updateServiceRecord(ctx *gin.Context) {
	update(ctx, h.adminService.UpdateServiceRecord)
}

func (h *APIHandler) deleteRouter(ctx *gin.Context) { remove(ctx, h.adminService.DeleteRouter) }
func (h *APIHandler) deleteAccelerateIP(ctx *gin.Context) {
	remove(ctx, h.adminService.DeleteAccelerateIP)
}
func (h *APIHandler) deleteNode(ctx *gin.Context)     { remove(ctx, h.adminService.DeleteNode) }
func (h *APIHandler) deleteInstance(ctx *gin.Context) { remove(ctx, h.adminService.DeleteInstance) }
func (h *APIHandler) deleteServiceRecord(ctx *gin.Context) {
	remove(ctx, h.adminService.DeleteServiceRecord)
}

func (h *APIHandler) getNodeAccelerateIPs(ctx *gin.Context) {
	uri, err := bindURI[dto.IDURI](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	items, err := h.adminService.GetNodeAccelerateIPs(ctx.Request.Context(), uri.ID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"items": items})
}

func (h *APIHandler) updateNodeAccelerateIPs(ctx *gin.Context) {
	uri, err := bindURI[dto.IDURI](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindJSON[dto.UpdateNodeAccelerateIPsReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.adminService.UpdateNodeAccelerateIPs(ctx.Request.Context(), uri.ID, *req); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"updated": true})
}

func (h *APIHandler) testRouterLogin(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := h.adminService.TestRouterLogin(ctx.Request.Context(), id); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"success": true})
}

func (h *APIHandler) routerStatus(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, err := h.adminService.RouterStatus(ctx.Request.Context(), id)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, item)
}

func list[T any](ctx *gin.Context, fn func(context.Context) ([]T, error)) {
	items, err := fn(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"items": items})
}

func create[TReq any, TResp any](ctx *gin.Context, fn func(context.Context, TReq) (*TResp, error)) {
	req, err := bindJSON[TReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, err := fn(ctx.Request.Context(), *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.Created(ctx, item)
}

func getByID[T any](ctx *gin.Context, fn func(context.Context, uint) (*T, error)) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, err := fn(ctx.Request.Context(), id)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, item)
}

func update[TReq any, TResp any](ctx *gin.Context, fn func(context.Context, uint, TReq) (*TResp, error)) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	req, err := bindJSON[TReq](ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	item, err := fn(ctx.Request.Context(), id, *req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, item)
}

func remove(ctx *gin.Context, fn func(context.Context, uint) error) {
	id, err := parseID(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if err := fn(ctx.Request.Context(), id); err != nil {
		handleError(ctx, err)
		return
	}
	response.OK(ctx, gin.H{"deleted": true})
}
