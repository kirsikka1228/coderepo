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
	"gitua/internal/model" // ✨ 引入 model 包
	"gitua/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ============================================================================
// 🧠 核心防线：100% 契约对齐的下游 Service 模拟对象 (Mock Object)
// ============================================================================

type MockRepoService struct {
	mock.Mock
}

// 1. 严格对应 CreateRepository 签名
func (m *MockRepoService) CreateRepository(ctx context.Context, req service.CreateRepoReq) (*model.Repository, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*model.Repository), args.Error(1)
	}
	return nil, args.Error(1)
}

// 2. 严格对应 GetRepositoryBranches 签名
func (m *MockRepoService) GetRepositoryBranches(ctx context.Context, repoID uint) ([]service.BranchResp, error) {
	args := m.Called(ctx, repoID)
	if args.Get(0) != nil {
		return args.Get(0).([]service.BranchResp), args.Error(1)
	}
	return nil, args.Error(1)
}

// 3. 严格对应 GetRepositoryCommits 签名
func (m *MockRepoService) GetRepositoryCommits(ctx context.Context, repoID uint, branch string, page, pageSize int) ([]service.CommitResp, error) {
	args := m.Called(ctx, repoID, branch, page, pageSize)
	if args.Get(0) != nil {
		return args.Get(0).([]service.CommitResp), args.Error(1)
	}
	return nil, args.Error(1)
}

// 4. 严格对应 GetRepositoryDiff 签名
func (m *MockRepoService) GetRepositoryDiff(ctx context.Context, repoID uint, fromHash, toHash string) ([]service.DiffFileResp, error) {
	args := m.Called(ctx, repoID, fromHash, toHash)
	if args.Get(0) != nil {
		return args.Get(0).([]service.DiffFileResp), args.Error(1)
	}
	return nil, args.Error(1)
}


func (m *MockRepoService) ListRepositories(ctx context.Context, userID uint) ([]model.Repository, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]model.Repository), args.Error(1)
}

func (m *MockRepoService) GetRepoByOwnerName(ctx context.Context, ownerName, repoName string) (*model.Repository, error) {
	args := m.Called(ctx, ownerName, repoName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Repository), args.Error(1)
}

func (m *MockRepoService) GetFileTree(ctx context.Context, repoID uint, branch, dirPath string) ([]service.FileEntry, error) {
	args := m.Called(ctx, repoID, branch, dirPath)
	return args.Get(0).([]service.FileEntry), args.Error(1)
}

func (m *MockRepoService) GetFileBlob(ctx context.Context, repoID uint, branch, filePath string) ([]byte, error) {
	args := m.Called(ctx, repoID, branch, filePath)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockRepoService) DeleteRepository(ctx context.Context, repoID uint, userID uint) error {
	args := m.Called(ctx, repoID, userID)
	return args.Error(0)
}

func (m *MockRepoService) CreateBranch(ctx context.Context, repoID uint, branchName, baseRef string) error {
	args := m.Called(ctx, repoID, branchName, baseRef)
	return args.Error(0)
}

func (m *MockRepoService) DeleteBranch(ctx context.Context, repoID uint, branchName string) error {
	args := m.Called(ctx, repoID, branchName)
	return args.Error(0)
}

func (m *MockRepoService) UpdateRepository(ctx context.Context, repoID uint, userID uint, req service.UpdateRepoReq) error {
	args := m.Called(ctx, repoID, userID, req)
	return args.Error(0)
}

func (m *MockRepoService) CommitFile(ctx context.Context, repoID uint, userID uint, req service.CommitFileReq) error {
	args := m.Called(ctx, repoID, userID, req)
	return args.Error(0)
}

func (m *MockRepoService) RestoreRepository(ctx context.Context, repoID uint) error {
	args := m.Called(ctx, repoID)
	return args.Error(0)
}

// SetupRepoRouter 初始化带有 JWT 假身份注入的代码仓库测试网关
func SetupRepoRouter(mockService *MockRepoService, mockUserID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(func(c *gin.Context) {
		c.Set("current_user_id", mockUserID)
		c.Next()
	})

	handler := api.NewRepoHandler(mockService) // 🎯 接口防线在此完美注入

	r.POST("/api/v1/repos", handler.CreateRepoHandler)
	r.GET("/api/v1/repos/:id/branches", handler.GetBranchesHandler)
	r.GET("/api/v1/repos/:id/commits", handler.GetCommitsHandler)
	return r
}

// ============================================================================
// 🚀 自动化集成打桩测试用例群
// ============================================================================

func TestCreateRepoHandler_ValidationFailed(t *testing.T) {
	mockSvc := &MockRepoService{}
	router := SetupRepoRouter(mockSvc, 99)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "请求参数校验不通过")
}

func TestCreateRepoHandler_Conflict(t *testing.T) {
	mockSvc := &MockRepoService{}

	expectReq := service.CreateRepoReq{
		Name:    "demo-repo",
		OwnerID: 99,
	}
	mockSvc.On("CreateRepository", mock.Anything, expectReq).
		Return(nil, errors.New("409 Conflict: 您旗下已存在同名的代码仓库"))

	router := SetupRepoRouter(mockSvc, 99)
	body, _ := json.Marshal(expectReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "您旗下已存在同名的代码仓库")
	mockSvc.AssertExpectations(t)
}

func TestGetBranchesHandler_InvalidID(t *testing.T) {
	mockSvc := &MockRepoService{}
	router := SetupRepoRouter(mockSvc, 99)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/abc/branches", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "不合法的仓库 ID 参数")
}

func TestCreateRepoHandler_Success(t *testing.T) {
	mockSvc := &MockRepoService{}
	expectReq := service.CreateRepoReq{
		Name:    "new-perfect-repo",
		OwnerID: 88,
	}

	// ✨ 核心修复：mock 返回值必须严格对齐 *model.Repository 类型契约
	fakeRepo := &model.Repository{
		ID:        1,
		Name:      "new-perfect-repo",
		OwnerID:   88,
		IsPrivate: false,
	}
	mockSvc.On("CreateRepository", mock.Anything, expectReq).Return(fakeRepo, nil)

	router := SetupRepoRouter(mockSvc, 88)
	body, _ := json.Marshal(expectReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockSvc.AssertExpectations(t)
}
