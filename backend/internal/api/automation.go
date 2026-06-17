package api

import (
	"context"
	"net/http"
	"strconv"

	"gitua/internal/model"
	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// ReleaseServiceInterface 🎯 契约定义：隔离 Release 物理 Git 操作
type ReleaseServiceInterface interface {
	CreateRelease(ctx context.Context, repoID uint, req service.CreateReleaseReq) (*model.Release, error)
	ListReleases(ctx context.Context, repoID uint, page, pageSize int) ([]model.Release, error)
	DeleteRelease(ctx context.Context, repoID, releaseID uint) error
}

// WebhookServiceInterface 🎯 契约定义：隔离 Webhook 持久化操作
type WebhookServiceInterface interface {
	AddWebhook(ctx context.Context, repoID uint, req service.CreateWebhookReq) (*model.Webhook, error)
	ListWebhooks(ctx context.Context, repoID uint) ([]model.Webhook, error)
}

type AutomationHandler struct {
	releaseService ReleaseServiceInterface // ✨ 核心防线：改用接口类型，支持 Mock 插桩
	webhookService WebhookServiceInterface // ✨ 核心防线：改用接口类型，支持 Mock 插桩
}

// NewAutomationHandler 🚀 工业级标准构造函数
func NewAutomationHandler(relSvc ReleaseServiceInterface, hookSvc WebhookServiceInterface) *AutomationHandler {
	return &AutomationHandler{
		releaseService: relSvc,
		webhookService: hookSvc,
	}
}

// CreateReleaseHandler 🚀 发布核心版本网关
func (h *AutomationHandler) CreateReleaseHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userIDVal, exists := c.Get("current_user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, "未登录或非法的用户上下文")
		return
	}

	var req service.CreateReleaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}
	req.CreatorID = userIDVal.(uint)

	rel, err := h.releaseService.CreateRelease(c.Request.Context(), uint(repoID), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, rel)
}

// ListReleasesHandler 📋 获取版本看板网关
func (h *AutomationHandler) ListReleasesHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	list, err := h.releaseService.ListReleases(c.Request.Context(), uint(repoID), page, pageSize)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, list)
}

// AddWebhookHandler 🔒 接入 Webhook 回调钩子网关
func (h *AutomationHandler) AddWebhookHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req service.CreateWebhookReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}

	hook, err := h.webhookService.AddWebhook(c.Request.Context(), uint(repoID), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, hook)
}

// ListWebhooksHandler 获取配置的全量 Webhook
func (h *AutomationHandler) ListWebhooksHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	hooks, err := h.webhookService.ListWebhooks(c.Request.Context(), uint(repoID))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, hooks)
}

// DeleteReleaseHandler handles DELETE /repositories/:id/releases/:release_id
func (h *AutomationHandler) DeleteReleaseHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	releaseID, _ := strconv.ParseUint(c.Param("release_id"), 10, 64)
	if err := h.releaseService.DeleteRelease(c.Request.Context(), uint(repoID), uint(releaseID)); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "release deleted")
}
