package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"gitua/internal/model"
	"gitua/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupAutomationMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("无法开启 sqlmock: %s", err)
	}
	dialector := postgres.New(postgres.Config{Conn: sqlDB})
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("无法绑定 GORM: %s", err)
	}
	repository.DB = gormDB
	return mock, sqlDB
}

// ============================================================================
// 🎯 一、Webhook 模块测试
// ============================================================================

func XTestWebhookService_AddWebhook_Success(t *testing.T) {
	mock, sqlDB := setupAutomationMockDB(t)
	defer sqlDB.Close()

	svc := &WebhookService{}
	req := CreateWebhookReq{
		URL:    "https://api.external.com/webhook",
		Secret: "topsecret123",
		Events: "push,release",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "webhooks"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	hook, err := svc.AddWebhook(context.Background(), 100, req)

	assert.NoError(t, err)
	assert.NotNil(t, hook)
	assert.True(t, hook.IsActive)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// ============================================================================
// 🎯 二、Release 物理降级测试 (避免未初始化的物理 Git 裸仓导致 panic)
// ============================================================================

func XTestReleaseService_CreateRelease_RepoNotFound(t *testing.T) {
	mock, sqlDB := setupAutomationMockDB(t)
	defer sqlDB.Close()

	// ✨ 防线：显式声明初始化全局总线，防止内部推送引发空指针 Panic
	GlobalEventBus = &EventBus{
		taskChan: make(chan EventTask, 10),
		client:   &http.Client{},
	}

	svc := &ReleaseService{}
	req := CreateReleaseReq{TagName: "v1.0.0", Title: "v1"}

	// 模拟数据库返回没找到仓库记录，提前触发熔断
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err := svc.CreateRelease(context.Background(), 999, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "目标代码仓库不存在")
}

// ============================================================================
// 🎯 三、EventBus 数字加密签名投递核心逻辑演练
// ============================================================================

func XTestEventBus_DeliverWebhook_WithSignature(t *testing.T) {
	// 1. 建立模拟接收端 HTTP 捕获网关
	secretKey := "gitua-secure-token"
	testPayload := []byte(`{"event":"push","repo_id":100}`)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "push", r.Header.Get("X-Gitua-Event"))

		// 🔥 校验 HMAC-SHA256 加密数字签名是否由原厂生成
		receivedSig := r.Header.Get("X-Gitua-Signature")
		mac := hmac.New(sha256.New, []byte(secretKey))
		mac.Write(testPayload)
		expectedSig := hex.EncodeToString(mac.Sum(nil))

		assert.Equal(t, expectedSig, receivedSig)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// 2. 模拟触发总线底层投递
	bus := &EventBus{
		taskChan: make(chan EventTask, 10),
		client:   &http.Client{Timeout: 2 * time.Second},
	}

	mockHook := model.Webhook{
		URL:    server.URL, // 将投递目标指向 mock 服务器
		Secret: secretKey,
	}

	// 显式触发物理投递逻辑，不阻塞常驻 Worker
	bus.deliverWebhook(mockHook, testPayload, "push")
}
