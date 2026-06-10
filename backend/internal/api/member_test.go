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

// ============================================================================
// 🧠 100% 对齐契约的 Member 下游 Mock 模型
// ============================================================================

type MockMemberService struct {
	mock.Mock
}

func (m *MockMemberService) AddMember(ctx context.Context, repoID uint, req service.AddMemberReq) error {
	args := m.Called(ctx, repoID, req)
	return args.Error(0)
}

func (m *MockMemberService) ListMembers(ctx context.Context, repoID uint) ([]service.MemberResp, error) {
	args := m.Called(ctx, repoID)
	if args.Get(0) != nil {
		return args.Get(0).([]service.MemberResp), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockMemberService) RemoveMember(ctx context.Context, repoID, targetUserID uint, reqUserID uint, reqUserRole model.Role) error {
	args := m.Called(ctx, repoID, targetUserID, reqUserID, reqUserRole)
	return args.Error(0)
}

func (m *MockMemberService) UpdateMemberRole(ctx context.Context, repoID, targetUserID uint, req service.UpdateMemberRoleReq, reqUserID uint, reqUserRole model.Role) error {
	args := m.Called(ctx, repoID, targetUserID, req, reqUserID, reqUserRole)
	return args.Error(0)
}


func SetupMemberRouter(mockService *MockMemberService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handler := api.NewMemberHandler(mockService)
	r.POST("/api/v1/repos/:id/members", handler.AddMemberHandler)
	r.GET("/api/v1/repos/:id/members", handler.ListMembersHandler)
	return r
}

// ============================================================================
// 🚀 自动化网关拦截断言用例群
// ============================================================================

// 1. 测试：非数字非法仓库 ID 直接阻断拦截 (400)
func TestAddMemberHandler_InvalidRepoID(t *testing.T) {
	mockSvc := &MockMemberService{}
	router := SetupMemberRouter(mockSvc)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/not-an-id/members", nil)

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "不合法的仓库 ID 参数")
}

// 2. 测试：精确捕获 409 成员重复添加错误，并映射为 http.StatusConflict (409)
func TestAddMemberHandler_ConflictMapping(t *testing.T) {
	mockSvc := &MockMemberService{}
	targetReq := service.AddMemberReq{
		UserID: 99,
		Role:   "developer",
	}

	// 打桩：使 Service 精确抛出 409 字符串错误
	mockSvc.On("AddMember", mock.Anything, uint(100), targetReq).
		Return(errors.New("409 Conflict: 该用户已经是团队成员，请勿重复添加"))

	router := SetupMemberRouter(mockSvc)

	body, _ := json.Marshal(targetReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/members", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code) // 验证状态码是否为 409
	assert.Contains(t, w.Body.String(), "该用户已经是团队成员")
	mockSvc.AssertExpectations(t)
}

// 3. 测试：正常渠道邀请成员成功 (200)
func TestAddMemberHandler_Success(t *testing.T) {
	mockSvc := &MockMemberService{}
	targetReq := service.AddMemberReq{
		UserID: 101,
		Role:   "reporter",
	}

	mockSvc.On("AddMember", mock.Anything, uint(100), targetReq).Return(nil)

	router := SetupMemberRouter(mockSvc)

	body, _ := json.Marshal(targetReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/100/members", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "成功邀请团队成员")
	mockSvc.AssertExpectations(t)
}
