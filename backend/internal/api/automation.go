package api

import (
	"net/http"
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type AutomationHandler struct {
	releaseService service.ReleaseService
	webhookService service.WebhookService
}

func NewAutomationHandler() *AutomationHandler {
	return &AutomationHandler{}
}

// CreateReleaseHandler 🚀 发布核心版本网关
func (h *AutomationHandler) CreateReleaseHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userIDVal, _ := c.Get("current_user_id")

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
