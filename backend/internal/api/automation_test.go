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
// 🧠 Mock 桩定义
// ============================================================================

type MockReleaseService struct {
	mock.Mock
}

func (m *MockReleaseService) CreateRelease(ctx context.Context, repoID uint, req service.CreateReleaseReq) (*model.Release, error) {
	args := m.Called(ctx, repoID, req)
	if args.Get(0) != nil {
		return args.Get(0).(*model.Release), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockReleaseService) ListReleases(ctx context.Context, repoID uint, page, pageSize int) ([]model.Release, error) {
	args := m.Called(ctx, repoID, page, pageSize)
	if args.Get(0) != nil {
		return args.Get(0).([]model.Release), args.Error(1)
	}
	return nil, args.Error(1)
}

type MockWebhookService struct {
	mock.Mock
}

func (m *MockWebhookService) AddWebhook(ctx context.Context, repoID uint, req service.CreateWebhookReq) (*model.Webhook, error) {
	args := m.Called(ctx, repoID, req)
	if args.Get(0) != nil {
		return args.Get(0).(*model.Webhook), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockWebhookService) ListWebhooks(ctx context.Context, repoID uint) ([]model.Webhook, error) {
	args := m.Called(ctx, repoID)
	if args.Get(0) != nil {
		return args.Get(0).([]model.Webhook), args.Error(1)
	}
	return nil, args.Error(1)
}

func SetupAutomationRouter(rel *MockReleaseService, hook *MockWebhookService, uid uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler := api.NewAutomationHandler(rel, hook)

	authMiddleware := func(c *gin.Context) {
		if uid > 0 {
			c.Set("current_user_id", uid)
		}
		c.Next()
	}

	r.POST("/api/v1/repos/:id/releases", authMiddleware, handler.CreateReleaseHandler)
	r.POST("/api/v1/repos/:id/webhooks", handler.AddWebhookHandler)
	return r
}

// ============================================================================
// 🚀 自动化网关层核心测试用例
// ============================================================================

func TestCreateReleaseHandler_Unauthorized(t *testing.T) {
	relSvc := &MockReleaseService{}
	hookSvc := &MockWebhookService{}
	router := SetupAutomationRouter(relSvc, hookSvc, 0) // 不注入登录态

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/releases", bytes.NewBuffer([]byte("{}")))

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateReleaseHandler_Success(t *testing.T) {
	relSvc := &MockReleaseService{}
	hookSvc := &MockWebhookService{}
	router := SetupAutomationRouter(relSvc, hookSvc, 42) // 注入用户 UID 42

	inputReq := service.CreateReleaseReq{
		TagName:   "v1.0.0",
		Title:     "初代黄金版本",
		Note:      "支持自动化总线",
		CreatorID: 42,
	}

	mockResult := &model.Release{
		RepositoryID: 100,
		TagName:      "v1.0.0",
		Title:        "初代黄金版本",
	}

	relSvc.On("CreateRelease", mock.Anything, uint(100), inputReq).Return(mockResult, nil)

	body, _ := json.Marshal(inputReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/releases", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "v1.0.0")
	relSvc.AssertExpectations(t)
}

func TestAddWebhookHandler_BadRequest(t *testing.T) {
	relSvc := &MockReleaseService{}
	hookSvc := &MockWebhookService{}
	router := SetupAutomationRouter(relSvc, hookSvc, 0)

	badReq := map[string]string{
		"url": "not-a-valid-url-format", // url 格式不合法触发 binding 熔断
	}
	body, _ := json.Marshal(badReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/webhooks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "参数校验失败")
}
