package integration_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"gitua/internal/config"
	"gitua/internal/middleware"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupAuthE2EEnvironment 链接真实的 PostgreSQL 沙箱并加载精确路径下的物理配置文件
func setupAuthE2EEnvironment(t *testing.T) *gorm.DB {
	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")

	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 跳过鉴权 E2E 测试，未检测到本地可运行的真实 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	// 真实环境 DDL 自动对齐
	_ = db.AutoMigrate(&model.Repository{}, &model.RepositoryMember{})

	return db
}

// generateRealTestToken 利用真实配置中的 Secret 密钥签发真实的物理 JWT 令牌
func generateRealTestToken(userID uint, expiresAt time.Duration) string {
	claims := service.CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresAt)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString([]byte(config.GlobalConfig.JWT.Secret))
	return tokenStr
}

// setupTestRouterMockHandler 组装带有真实双重中间件防御墙的测试路由
func setupTestRouterMockHandler() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	protectedGroup := r.Group("/api/v1/repos/:id")
	protectedGroup.Use(middleware.JWTAuthMiddleware(), middleware.RequireRepoRole("developer"))
	{
		protectedGroup.POST("/write-action", func(c *gin.Context) {
			response.Success(c, "success-pass-through")
		})
	}
	return r
}

// ============================================================================
// 🔒 鉴权与 RBAC 多租户物理拦截端到端（E2E）核心用例
// ============================================================================

func TestE2E_JWT_Auth_Boundaries(t *testing.T) {
	setupAuthE2EEnvironment(t)
	router := setupTestRouterMockHandler()

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectedMsg    string
	}{
		{
			name:           "请求完全未携带 Token",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedMsg:    "请求未携带认证凭证",
		},
		{
			name:           "Token 缺少 Bearer 协议前缀",
			authHeader:     "BadTokenString123456",
			expectedStatus: http.StatusUnauthorized,
			expectedMsg:    "认证凭证格式不合法",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/10/write-action", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedMsg)
		})
	}
}

func TestE2E_RBAC_Dynamic_Downgrade_And_Access(t *testing.T) {
	db := setupAuthE2EEnvironment(t)
	router := setupTestRouterMockHandler()

	const (
		testUserID  = uint(800)
		testRepoID  = uint(900)
		ownerUserID = uint(999)
	)

	// 🅰️ 种子数据清洗
	db.Exec("DELETE FROM repository_members WHERE repository_id = ? OR user_id = ?", testRepoID, testUserID)
	db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
	db.Exec("DELETE FROM users WHERE id IN (?, ?)", testUserID, ownerUserID)

	// 🚀 注入测试种子用户，规避物理非空约束
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		testUserID, "tester@gitua.com", "mock_password_hash_val", "E2ETester")
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		ownerUserID, "owner@gitua.com", "mock_password_hash_val", "RepoOwner")

	// 插入代码仓建立物理外键关联
	repoEntity := model.Repository{
		ID:        testRepoID,
		Name:      "e2e-rbac-fortress",
		IsPrivate: true,
		OwnerID:   ownerUserID,
	}
	err := db.Create(&repoEntity).Error
	assert.NoError(t, err)

	validToken := generateRealTestToken(testUserID, 1*time.Hour)

	t.Run("不在协同名单内的恶意探测阻断", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/900/write-action", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "越权拦截：您无权访问该私有代码仓库")
	})

	memberEntity := model.RepositoryMember{
		RepositoryID: testRepoID,
		UserID:       testUserID,
		Role:         "reporter",
	}
	db.Create(&memberEntity)

	t.Run("Reporter 角色权重太低阻断", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/900/write-action", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
		// 🎯 完美同步您项目中真实的中间件拦截错误提示文案
		assert.Contains(t, w.Body.String(), "越权拦截：您的协作权限级别不足，拒绝执行该敏感操作")
	})

	db.Model(&model.RepositoryMember{}).
		Where("repository_id = ? AND user_id = ?", testRepoID, testUserID).
		Update("role", "developer")

	t.Run("动态提权至 Developer 放行", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/repos/900/write-action", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "success-pass-through")
	})

	// 🧹 擦除痕迹，释放物理资源
	t.Cleanup(func() {
		db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", testUserID, ownerUserID)
	})
}
