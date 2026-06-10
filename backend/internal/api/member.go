package api

import (
	"context"
	"net/http"
	"strconv"

	"gitua/internal/model"
	"gitua/internal/service"
	"gitua/pkg/response"

	"errors"
	"github.com/gin-gonic/gin"

	perrors "gitua/pkg/errors"
)

// MemberServiceInterface 🎯 契约定义：解耦控制层与具体的业务逻辑层
type MemberServiceInterface interface {
	AddMember(ctx context.Context, repoID uint, req service.AddMemberReq) error
	ListMembers(ctx context.Context, repoID uint) ([]service.MemberResp, error)
	RemoveMember(ctx context.Context, repoID, targetUserID uint, reqUserID uint, reqUserRole model.Role) error
	UpdateMemberRole(ctx context.Context, repoID, targetUserID uint, req service.UpdateMemberRoleReq, reqUserID uint, reqUserRole model.Role) error // 假设 service 对应的返回结构体为 MemberResp，请根据实际 service 文件里的命名微调
}

type MemberHandler struct {
	memberService MemberServiceInterface // ✨ 核心防线：改用接口类型，支持 Mock 插桩
}

// NewMemberHandler 🚀 工业级标准构造函数
func NewMemberHandler(svc MemberServiceInterface) *MemberHandler {
	return &MemberHandler{
		memberService: svc,
	}
}

// AddMemberHandler 🛡️ 添加仓库协同成员网关
func (h *MemberHandler) AddMemberHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	var req service.AddMemberReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}

	if err := h.memberService.AddMember(c.Request.Context(), uint(repoID), req); err != nil {
		if err.Error() == "409 Conflict: 该用户已经是团队成员，请勿重复添加" {
			response.Fail(c, http.StatusConflict, err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "成功邀请团队成员")
}

// ListMembersHandler 📋 获取仓库协同成员列表网关
func (h *MemberHandler) ListMembersHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	members, err := h.memberService.ListMembers(c.Request.Context(), uint(repoID))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, members)
}


// RemoveMemberHandler handles DELETE /:id/members/:user_id
func (h *MemberHandler) RemoveMemberHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	targetUserID, _ := strconv.ParseUint(c.Param("user_id"), 10, 64)

	reqUserID, _ := c.Get("current_user_id")
	role, _ := c.Get("repo_member_role")

	err := h.memberService.RemoveMember(
		c.Request.Context(),
		uint(repoID), uint(targetUserID),
		reqUserID.(uint), model.Role(role.(string)),
	)
	if err != nil {
		status := 500
		if errors.Is(err, perrors.ErrNotFound) { status = 404 }
		if errors.Is(err, perrors.ErrForbidden) { status = 403 }
		response.Fail(c, status, err.Error())
		return
	}
	response.Success(c, "member removed")
}

// UpdateMemberRoleHandler handles PUT /:id/members/:user_id
func (h *MemberHandler) UpdateMemberRoleHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	targetUserID, _ := strconv.ParseUint(c.Param("user_id"), 10, 64)

	var req service.UpdateMemberRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	reqUserID, _ := c.Get("current_user_id")
	role, _ := c.Get("repo_member_role")

	err := h.memberService.UpdateMemberRole(
		c.Request.Context(),
		uint(repoID), uint(targetUserID), req,
		reqUserID.(uint), model.Role(role.(string)),
	)
	if err != nil {
		status := 500
		if errors.Is(err, perrors.ErrNotFound) { status = 404 }
		if errors.Is(err, perrors.ErrForbidden) { status = 403 }
		if errors.Is(err, perrors.ErrBadRequest) { status = 400 }
		response.Fail(c, status, err.Error())
		return
	}
	response.Success(c, "role updated")
}
