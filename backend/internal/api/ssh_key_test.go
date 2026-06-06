package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitua/internal/api"
	"gitua/internal/model"
	"gitua/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ============================================================================
// 🧠 Mock 对象：对齐 SSHKey 接口契约
// ============================================================================

type MockSSHKeyService struct {
	mock.Mock
}

func (m *MockSSHKeyService) AddUserSSHKey(ctx context.Context, req service.AddSSHKeyReq) (*model.UserSSHKey, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*model.UserSSHKey), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSSHKeyService) ListUserSSHKeys(ctx context.Context, userID uint) ([]model.UserSSHKey, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]model.UserSSHKey), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSSHKeyService) VerifySSHPhysicalAccess(ctx context.Context, publicKeyConn string, ownerName, repoName, opType string) (bool, error) {
	args := m.Called(ctx, publicKeyConn, ownerName, repoName, opType)
	return args.Bool(0), args.Error(1)
}

// SetupSSHKeyRouter 模拟包含鉴权中间件上下文注入的网关环境
func SetupSSHKeyRouter(mockService *MockSSHKeyService, injectUser bool, uid uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handler := api.NewSSHKeyHandler(mockService)

	// 仿真中间件：按需注入 current_user_id
	authMiddleware := func(c *gin.Context) {
		if injectUser {
			c.Set("current_user_id", uid)
		}
		c.Next()
	}

	r.POST("/api/v1/ssh_keys", authMiddleware, handler.AddSSHKeyHandler)
	r.GET("/api/v1/ssh_keys", authMiddleware, handler.ListSSHKeysHandler)
	return r
}

// ============================================================================
// 🚀 SSH 网关层核心测试用例群
// ============================================================================

// 1. 测试：无 Token 或中间件未注入上下文时的越权熔断 (401)
func TestAddSSHKeyHandler_Unauthorized(t *testing.T) {
	mockSvc := &MockSSHKeyService{}
	router := SetupSSHKeyRouter(mockSvc, false, 0) // 故意不注入登录态

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/ssh_keys", nil)

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "未登录或非法的用户上下文")
}

// 2. 测试：参数校验失败拦截 (如缺少 title 参数返回 400)
func TestAddSSHKeyHandler_BadRequest(t *testing.T) {
	mockSvc := &MockSSHKeyService{}
	router := SetupSSHKeyRouter(mockSvc, true, 42)

	badReq := map[string]string{
		"public_key": "ssh-rsa AAAAB3Nza...", // 故意不传 title
	}
	body, _ := json.Marshal(badReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/ssh_keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "参数校验失败")
}

// 3. 测试：正常渠道成功添加 SSH 密钥并回传实体 (200)
func TestAddSSHKeyHandler_Success(t *testing.T) {
	mockSvc := &MockSSHKeyService{}
	targetReq := service.AddSSHKeyReq{
		Title:     "工作电脑公钥",
		PublicKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIK...",
		UserID:    42, // 期望被中间件覆盖后的值
	}

	mockResult := &model.UserSSHKey{
		UserID:      42,
		Title:       "工作电脑公钥",
		Fingerprint: "aa:bb:cc:dd",
	}

	mockSvc.On("AddUserSSHKey", mock.Anything, targetReq).Return(mockResult, nil)

	router := SetupSSHKeyRouter(mockSvc, true, 42)
	body, _ := json.Marshal(targetReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/ssh_keys", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "aa:bb:cc:dd")
	mockSvc.AssertExpectations(t)
}
