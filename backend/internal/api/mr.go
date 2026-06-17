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

// MRServiceInterface 🎯 契约接口：完全解耦控制层与物理层
type MRServiceInterface interface {
	CreateMergeRequest(ctx context.Context, repoID uint, req service.CreateMRReq) (*model.MergeRequest, error)
	GetMergeRequestList(ctx context.Context, repoID uint, status string, page, pageSize int) ([]model.MergeRequest, error)
	GetMergeRequestDetail(ctx context.Context, repoID uint, mrID uint) (*service.MRDetailResp, error)
	MergeMR(ctx context.Context, repoID uint, mrID uint, userID uint) error
	ForceMergeMR(ctx context.Context, repoID uint, mrID uint, userID uint, reason string) error
	CloseMR(ctx context.Context, repoID uint, mrID uint, userID uint) error
	DeleteMR(ctx context.Context, repoID uint, mrID uint, userID uint) error
	UpsertBranchProtection(ctx context.Context, repoID uint, req service.SetProtectionReq) error
}

type MRHandler struct {
	mrService MRServiceInterface
}

// NewMRHandler 🚀 构造函数
func NewMRHandler(svc MRServiceInterface) *MRHandler {
	return &MRHandler{
		mrService: svc,
	}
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

// MergeMRHandler ⚖️ 执行代码分支原子合并网关
func (h *MRHandler) MergeMRHandler(c *gin.Context) {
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

	// 🎯 修正：调用真实的 MergeMR
	err = h.mrService.MergeMR(c.Request.Context(), uint(repoID), uint(mrID), currentUserID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"msg": "分支代码已成功原子化合并并封存"})
}

// GetMRListHandler 📜 条件式流式检索合并请求列表网关
func (h *MRHandler) GetMRListHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	status := c.DefaultQuery("status", "open")
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	mrs, err := h.mrService.GetMergeRequestList(c.Request.Context(), uint(repoID), status, page, pageSize)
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

	err = h.mrService.UpsertBranchProtection(c.Request.Context(), uint(repoID), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"msg": "分支保护配置已成功更迭"})
}

// ForceMergeMRHandler handles POST /:id/mrs/:mr_id/force-merge
func (h *MRHandler) ForceMergeMRHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	mrID, _ := strconv.ParseUint(c.Param("mr_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "reason is required")
		return
	}

	if err := h.mrService.ForceMergeMR(c.Request.Context(), uint(repoID), uint(mrID), userID, req.Reason); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "force merged")
}

// CloseMRHandler handles PUT /:id/mrs/:mr_id/close
func (h *MRHandler) CloseMRHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	mrID, _ := strconv.ParseUint(c.Param("mr_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	if err := h.mrService.CloseMR(c.Request.Context(), uint(repoID), uint(mrID), userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "mr closed")
}

// DeleteMRHandler handles DELETE /:id/mrs/:mr_id
func (h *MRHandler) DeleteMRHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	mrID, _ := strconv.ParseUint(c.Param("mr_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	if err := h.mrService.DeleteMR(c.Request.Context(), uint(repoID), uint(mrID), userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "mr deleted")
}
