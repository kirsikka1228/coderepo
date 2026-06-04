package api

import (
	"net/http"
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type MRHandler struct {
	mrService service.MRService
}

// CreateMRHandler 🚀 创建合并请求网关
func (h *MRHandler) CreateMRHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	userIDVal, _ := c.Get("current_user_id")
	currentUserID := userIDVal.(uint)

	var req service.CreateMRReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}
	req.CreatorID = currentUserID

	mr, err := h.mrService.CreateMergeRequest(c.Request.Context(), uint(repoID), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, mr)
}

// MergeExecutionHandler 💥 触发状态机合并履约网关
func (h *MRHandler) MergeExecutionHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	mrIDStr := c.Param("mr_id")
	mrID, err := strconv.ParseUint(mrIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的合并请求 ID 参数")
		return
	}

	userIDVal, _ := c.Get("current_user_id")
	currentUserID := userIDVal.(uint)

	if err := h.mrService.HandleMergeExecution(c.Request.Context(), uint(repoID), uint(mrID), currentUserID); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "代码已流式快进合并，状态机成功完结")
}

// ListMRsHandler 📋 获取合并请求列表网关
func (h *MRHandler) ListMRsHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	status := c.Query("status") // open, merged, closed
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	mrs, err := h.mrService.ListMergeRequests(c.Request.Context(), uint(repoID), status, page, pageSize)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, mrs)
}

// GetMRDetailHandler 🔍 获取 MR 详情与物理 Diff 补丁网关
func (h *MRHandler) GetMRDetailHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	mrIDStr := c.Param("mr_id")
	mrID, err := strconv.ParseUint(mrIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的合并请求 ID 参数")
		return
	}

	detail, err := h.mrService.GetMergeRequestDetail(c.Request.Context(), uint(repoID), uint(mrID))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, detail)
}

// SetProtectionHandler 🔒 设置或调整分支保护规则网关
func (h *MRHandler) SetProtectionHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	var req service.SetProtectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}

	if err := h.mrService.UpsertBranchProtection(c.Request.Context(), uint(repoID), req); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "分支保护规则已成功应用并加锁")
}
