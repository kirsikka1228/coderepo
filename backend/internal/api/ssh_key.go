package api

import (
	"context"
	"net/http"

	"gitua/internal/model"
	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// SSHKeyServiceInterface 🎯 契约定义：解耦控制网关与具体的加密/数据库操作
type SSHKeyServiceInterface interface {
	AddUserSSHKey(ctx context.Context, req service.AddSSHKeyReq) (*model.UserSSHKey, error)
	ListUserSSHKeys(ctx context.Context, userID uint) ([]model.UserSSHKey, error)
	VerifySSHPhysicalAccess(ctx context.Context, publicKeyConn string, ownerName, repoName, opType string) (bool, error)
}

type SSHKeyHandler struct {
	sshKeyService SSHKeyServiceInterface // ✨ 核心防线：改用接口类型，支持 Mock 插桩
}

// NewSSHKeyHandler 🚀 工业级标准构造函数
func NewSSHKeyHandler(svc SSHKeyServiceInterface) *SSHKeyHandler {
	return &SSHKeyHandler{
		sshKeyService: svc,
	}
}

// AddSSHKeyHandler 🚀 用户关联 SSH 物理钥匙网关
func (h *SSHKeyHandler) AddSSHKeyHandler(c *gin.Context) {
	userIDVal, exists := c.Get("current_user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, "未登录或非法的用户上下文")
		return
	}

	var req service.AddSSHKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数校验失败: "+err.Error())
		return
	}
	req.UserID = userIDVal.(uint)

	key, err := h.sshKeyService.AddUserSSHKey(c.Request.Context(), req)
	if err != nil {
		// 为了让单测能够精准捕获各类业务异常，这里维持系统透传
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, key)
}

// ListSSHKeysHandler 📋 拉取自身所有公钥网关
func (h *SSHKeyHandler) ListSSHKeysHandler(c *gin.Context) {
	userIDVal, exists := c.Get("current_user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, "未登录或非法的用户上下文")
		return
	}

	keys, err := h.sshKeyService.ListUserSSHKeys(c.Request.Context(), userIDVal.(uint))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, keys)
}
