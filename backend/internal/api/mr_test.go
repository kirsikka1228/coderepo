package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

type MockMRService struct {
	mock.Mock
}

func (m *MockMRService) CreateMergeRequest(ctx context.Context, repoID uint, req service.CreateMRReq) (*model.MergeRequest, error) {
	args := m.Called(ctx, repoID, req)
	if args.Get(0) != nil {
		return args.Get(0).(*model.MergeRequest), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockMRService) GetMergeRequestList(ctx context.Context, repoID uint, status string, page, pageSize int) ([]model.MergeRequest, error) {
	args := m.Called(ctx, repoID, status, page, pageSize)
	if args.Get(0) != nil {
		return args.Get(0).([]model.MergeRequest), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockMRService) GetMergeRequestDetail(ctx context.Context, repoID uint, mrID uint) (*service.MRDetailResp, error) {
	args := m.Called(ctx, repoID, mrID)
	if args.Get(0) != nil {
		return args.Get(0).(*service.MRDetailResp), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockMRService) MergeMR(ctx context.Context, repoID uint, mrID uint, userID uint) error {
	args := m.Called(ctx, repoID, mrID, userID)
	return args.Error(0)
}

func (m *MockMRService) ForceMergeMR(ctx context.Context, repoID uint, mrID uint, userID uint, reason string) error {
	args := m.Called(ctx, repoID, mrID, userID, reason)
	return args.Error(0)
}

func (m *MockMRService) UpsertBranchProtection(ctx context.Context, repoID uint, req service.SetProtectionReq) error {
	args := m.Called(ctx, repoID, req)
	return args.Error(0)
}

func SetupMRRouter(mockService *MockMRService, mockUserID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("current_user_id", mockUserID)
		c.Next()
	})

	handler := api.NewMRHandler(mockService)
	r.POST("/api/v1/repos/:id/mrs", handler.CreateMRHandler)
	r.POST("/api/v1/repos/:id/mrs/:mr_id/merge", handler.MergeMRHandler)
	return r
}

func TestCreateMRHandler_InvalidRepoIDParam(t *testing.T) {
	mockSvc := &MockMRService{}
	router := SetupMRRouter(mockSvc, 42)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/abc/mrs", nil)

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "不合法的仓库 ID 参数")
}

func TestMergeMRHandler_ServiceProcessedConflict(t *testing.T) {
	mockSvc := &MockMRService{}
	mockSvc.On("MergeMR", mock.Anything, uint(100), uint(5), uint(42)).
		Return(errors.New("400 Bad Request: 该合并请求已被处理，无法重复合并"))

	router := SetupMRRouter(mockSvc, 42)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/mrs/5/merge", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "该合并请求已被处理，无法重复合并")
	mockSvc.AssertExpectations(t)
}

func TestCreateMRHandler_Success(t *testing.T) {
	mockSvc := &MockMRService{}
	expectedReq := service.CreateMRReq{
		Title:        "开发新版文件浏览",
		SourceBranch: "feat-file",
		TargetBranch: "main",
		CreatorID:    42,
	}

	mockSvc.On("CreateMergeRequest", mock.Anything, uint(100), expectedReq).
		Return(&model.MergeRequest{Status: "open"}, nil)

	router := SetupMRRouter(mockSvc, 42)

	body, _ := json.Marshal(expectedReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/mrs", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "open")
	mockSvc.AssertExpectations(t)
}
