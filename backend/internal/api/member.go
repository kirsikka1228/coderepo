package api

import (
	"net/http"
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type MemberHandler struct {
	memberService service.MemberService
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
