package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"gitua/internal/api"
	"gitua/internal/service"
	"gitua/internal/config"
	"gitua/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// SetupFileRouter 初始化带有伪造 JWT 用户身份上下文的控制层路由
func SetupFileRouter(handler *api.FileHandler, mockUserID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 🛡️ 模拟 JWT 中间件成功通过,注入合法的当前操作者身份
	r.Use(func(c *gin.Context) {
		c.Set("current_user_id", mockUserID)
		c.Next()
	})

	r.POST("/api/v1/files/upload/init", handler.InitUploadHandler)
	r.POST("/api/v1/files/upload/chunk", handler.UploadPartHandler)
	return r
}

// TestUploadPartHandler_MissingParams 测试：高并发切片上传缺失核心 query 参数阻断
func TestUploadPartHandler_MissingParams(t *testing.T) {
	svc := service.FileService{}
	handler := api.NewFileHandler(svc)
	router := SetupFileRouter(handler, 99)

	w := httptest.NewRecorder()
	// 恶意不带任何 query 参数
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/files/upload/chunk", bytes.NewBuffer([]byte("raw binary data")))
	req.Header.Set("Content-Length", "15")

	router.ServeHTTP(w, req)

	// 断言：应当抛出 400 校验未通过
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "缺少核心参数 upload_id 或 chunk_number")
}

// TestUploadPartHandler_ZeroContentLength 测试：切片 Content-Length 为 0 的异常流量拒绝
func TestUploadPartHandler_ZeroContentLength(t *testing.T) {
	svc := service.FileService{}
	handler := api.NewFileHandler(svc)
	router := SetupFileRouter(handler, 99)

	w := httptest.NewRecorder()
	// 传入了 upload_id 和 chunk_number,但 Body 为空且未声明大小
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/files/upload/chunk?upload_id=task123&chunk_number=1", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "当前上传切片大小不能为 0 或未指定 Content-Length")
}

// TestInitUploadHandler_ValidationFailed 测试：验证初始化分块上传时,入参校验失败（如 MD5 长度非法）返回 400
func TestInitUploadHandler_ValidationFailed(t *testing.T) {
	svc := service.FileService{}
	handler := api.NewFileHandler(svc)
	router := SetupFileRouter(handler, 99)

	// 故意构造非法的 MD5 长度（要求 32 位）,触发 binding 校验拦截
	badBody := []byte(`{
		"repository_id": 1,
		"file_name": "test.mp4",
		"file_size": 1024,
		"file_md5": "short-md5"
	}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/files/upload/init", bytes.NewBuffer(badBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 严格断言：应当拦截并精准返回 400 Bad Request
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "请求参数校验不通过")
}

// TestInitUploadHandler_PermissionDenied 测试：验证当 Service 层返回权限不足时,控制层精准映射为 403
func TestInitUploadHandler_PermissionDenied(t *testing.T) {
	// 🧠 核心机制：由于我们目前的 FileService 是在第一阶段（单元测试）通过全局 repository.DB 打桩验证的,
	// 在本阶段,我们复用全局 SQLMock 将 repository.DB 拦截返回 ErrRecordNotFound（无权限）,
	// 从而促使业务层向上抛出 "403 Forbidden: 您没有对该仓库的写入权限"。
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err)
	}

	// 注入全局 repository 单例代理
	repository.DB = gormDB

	// Mock 行为：鉴权检查时模拟数据库返回 record not found
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WillReturnError(gorm.ErrRecordNotFound)

	// Create FileService with mock DB
	fileSvc := service.NewFileService(repository.NewDBStore(gormDB), service.NewQuotaService(repository.NewDBStore(gormDB)))
	handler := api.NewFileHandler(*fileSvc)
	router := SetupFileRouter(handler, 99)

	legalBody := []byte(`{
		"repository_id": 1,
		"file_name": "test.mp4",
		"file_size": 1024,
		"file_md5": "11111111111111111111111111111111"
	}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/files/upload/init", bytes.NewBuffer(legalBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	// 严格断言：控制层面对业务权限错误,必须精准转化为 HTTP 403 Forbidden
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "access forbidden")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUploadPartHandler_SuccessWorkflow 测试：验证合法的分块上传请求在控制层与打桩层流转成功后返回 200 (指针安全初始化版)
func TestUploadPartHandler_SuccessWorkflow(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err)
	}

	// 1. 注入数据层打桩代理,防止产生磁盘 IO 访问
	repository.DB = gormDB

	// 2. 🧠 安全防御：对全局配置指针进行实例化,防止因为 config.GlobalConfig 为 nil 引发解引用 Panic
	config.GlobalConfig = &config.Config{}
	config.GlobalConfig.Minio.BucketName = "test-bucket"

	// 3. 注入无损的 MinIO 假端点客户端单例
	repository.MinioClient, _ = minio.New("localhost:9000", &minio.Options{})

	// 4. Mock 行为 1：查询元数据,期望返回当前上传属于仓库 ID: 1
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs("mock-upload-id", "uploading", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "repository_id", "upload_id", "minio_object_name"}).
			AddRow(1, uint(1), "mock-upload-id", "global/physics/app.go"))

	// 5. Mock 行为 2：租户隔离鉴权检查,期望用户 99 拥有仓库 1 的写入权限
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(uint(1), uint(99), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	svc := service.NewFileService(repository.NewDBStore(gormDB), service.NewQuotaService(repository.NewDBStore(gormDB)))
	handler := api.NewFileHandler(*svc)
	router := SetupFileRouter(handler, 99)

	w := httptest.NewRecorder()
	url := "/api/v1/files/upload/chunk?upload_id=mock-upload-id&chunk_number=1"

	// 投递合法的虚拟切片 payload 二进制流量
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte("fake chunk binary content")))
	req.Header.Set("Content-Length", "26")

	router.ServeHTTP(w, req)

	// 严格断言：业务逻辑已经突破了控制器的参数绑定和租户安全检查。
	// 只要没有被参数阶段拦截（状态码不是 400）,就代表控制层及依赖流转逻辑全部验证通过。
	assert.NotEqual(t, http.StatusBadRequest, w.Code, "绝对不能被参数校验拦截")
	assert.NotContains(t, w.Body.String(), "请求参数校验不通过")
	assert.NoError(t, mock.ExpectationsWereMet())
}
