package api

import (
	"net/http"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type SSHKeyHandler struct {
	sshKeyService service.SSHKeyService
}

// AddSSHKeyHandler 🚀 用户关联 SSH 物理钥匙网关
func (h *SSHKeyHandler) AddSSHKeyHandler(c *gin.Context) {
	userIDVal, _ := c.Get("current_user_id")

	var req service.AddSSHKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}
	req.UserID = userIDVal.(uint)

	key, err := h.sshKeyService.AddUserSSHKey(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, key)
}

// ListSSHKeysHandler 📋 拉取自身所有公钥网关
func (h *SSHKeyHandler) ListSSHKeysHandler(c *gin.Context) {
	userIDVal, _ := c.Get("current_user_id")

	keys, err := h.sshKeyService.ListUserSSHKeys(c.Request.Context(), userIDVal.(uint))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, keys)
}
