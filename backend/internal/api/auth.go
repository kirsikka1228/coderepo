package api

import (
	"net/http"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler creates an AuthHandler with injected AuthService
func NewAuthHandler(svc service.AuthService) *AuthHandler {
	return &AuthHandler{authService: svc}
}


// RegisterHandler 处理用户注册
func (h *AuthHandler) RegisterHandler(c *gin.Context) {
	var req service.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数校验不通过: "+err.Error())
		return
	}

	err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"status": "user registered successfully"})
}

// LoginHandler 处理用户登录
func (h *AuthHandler) LoginHandler(c *gin.Context) {
	var req service.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数校验不通过: "+err.Error())
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.Success(c, resp)
}

// RefreshHandler handles POST /auth/refresh
func (h *AuthHandler) RefreshHandler(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	resp, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Fail(c, 401, err.Error())
		return
	}
	response.Success(c, resp)
}

func (h *AuthHandler) UpdateProfileHandler(c *gin.Context) {
	userIDVal, exists := c.Get("current_user_id")
	if !exists { response.Fail(c, http.StatusUnauthorized, "not authenticated"); return }
	var req service.UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil { response.Fail(c, http.StatusBadRequest, err.Error()); return }
	if err := h.authService.UpdateProfile(c.Request.Context(), userIDVal.(uint), req); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error()); return
	}
	response.Success(c, "profile updated")
}
