package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"gitua/internal/api"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// SetupAuthRouter 初始化纯净的路由（不含 DB 的 AuthService）
func SetupAuthRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := service.NewAuthService(repository.NewDBStore(repository.DB))
	handler := api.NewAuthHandler(*svc)
	r.POST("/api/v1/auth/register", handler.RegisterHandler)
	r.POST("/api/v1/auth/login", handler.LoginHandler)
	r.POST("/api/v1/auth/refresh", handler.RefreshHandler)
	return r
}

// TestRegisterHandler_ValidationFailed 测试：前端传参格式不合规（Validator 拦截拦截测试）
func TestRegisterHandler_ValidationFailed(t *testing.T) {
	router := SetupAuthRouter()

	// 构造非法的入参（邮箱不合法、密码太短、昵称太短）
	badReq := service.RegisterReq{
		Email:    "not-an-email",
		Password: "123", // 小于 binding:"min=6"
		Nickname: "a",   // 小于 binding:"min=2"
	}
	body, _ := json.Marshal(badReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 断言：应当返回 400 Bad Request
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "请求参数校验不通过")
}

// TestRegisterHandler_Success 测试：验证当前端参数合法且 Service 顺利落库时，控制器响应 200 成功状态
func TestRegisterHandler_Success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err)
	}
	repository.DB = gormDB

	// Mock 行为：1. 邮箱未被注册 (RecordNotFound)； 2. 正常插入用户记录成功
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnError(gorm.ErrRecordNotFound)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	router := SetupAuthRouter()
	goodReq := service.RegisterReq{
		Email:    "handler_ok@gitua.com",
		Password: "password123",
		Nickname: "handler_boy",
	}
	body, _ := json.Marshal(goodReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 严格断言：必须响应 200 成功，且回执指定文本
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "user registered successfully")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLoginHandler_ValidationFailed 测试：验证登录时前端参数校验失败（邮箱格式不合规）返回 400
func TestLoginHandler_ValidationFailed(t *testing.T) {
	router := SetupAuthRouter()

	badReq := service.LoginReq{
		Email:    "invalid-email-format",
		Password: "short",
	}
	body, _ := json.Marshal(badReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 严格断言：格式不合规，控制层必须将其拦截在参数绑定阶段，响应 400
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "请求参数校验不通过")
}

// TestLoginHandler_Unauthorized 测试：验证用户不存在或密码错误时，控制器精准映射响应 401
func TestLoginHandler_Unauthorized(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err)
	}
	repository.DB = gormDB

	// Mock 行为：登录查询时找不到该用户记录
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnError(gorm.ErrRecordNotFound)

	router := SetupAuthRouter()
	loginReq := service.LoginReq{
		Email:    "hacker@gitua.com",
		Password: "wrong_password",
	}
	body, _ := json.Marshal(loginReq)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 严格断言：鉴权失败控制层必须恪守安全契约，响应 401 状态码
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}
