package integration_test

import (
	"bytes"
	"encoding/json"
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

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupRouterE2EEnvironment 初始化真实的 PostgreSQL 数据库连接
func setupRouterE2EEnvironment(t *testing.T) *gorm.DB {
	gin.SetMode(gin.TestMode)

	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")
	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 未检测到 PostgreSQL 沙箱: %v", err)
	}
	repository.DB = db

	// 自动迁移仓库相关结构
	_ = db.AutoMigrate(&model.Repository{}, &model.RepositoryMember{})
	return db
}

// generateMockJWT 生成包含 userID 的真实 JWT Token
func generateMockJWT(userID uint) string {
	claims := service.CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	secret := config.GlobalConfig.JWT.Secret
	if secret == "" {
		secret = "gitua_default_secret_key_2026"
	}
	tokenStr, _ := token.SignedString([]byte(secret))
	return tokenStr
}

// TestE2E_MiddlewareAndRouterPipeline 权限中间件全链路端到端演练
func TestE2E_MiddlewareAndRouterPipeline(t *testing.T) {
	db := setupRouterE2EEnvironment(t)

	const (
		ownerUserID  = uint(601)
		hackerUserID = uint(602)
		targetRepoID = uint(301)
	)

	// 清理脏数据
	db.Exec("DELETE FROM repository_members WHERE repository_id = ?", targetRepoID)
	db.Exec("DELETE FROM repositories WHERE id = ?", targetRepoID)
	db.Exec("DELETE FROM users WHERE id IN (?, ?)", ownerUserID, hackerUserID)

	// 🎯 彻底终结非空约束的致命痛点：
	// 把目前踩出来的所有必填字段：id、email、password_hash、nickname 全部带齐插入。
	insertSQL := `INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) 
	              VALUES (?, ?, 'mock_hash', 'e2e_user', NOW(), NOW()) ON CONFLICT (id) DO NOTHING`
	db.Exec(insertSQL, ownerUserID, "owner_e2e@gitua.com")
	db.Exec(insertSQL, hackerUserID, "hacker_e2e@gitua.com")

	// 建立测试仓库
	repoEntity := model.Repository{
		ID:        targetRepoID,
		Name:      "gateway-security-fortress",
		IsPrivate: true,
		OwnerID:   ownerUserID,
	}
	assert.NoError(t, db.Create(&repoEntity).Error)

	// 绑定 Owner 协同角色
	db.Exec("INSERT INTO repository_members (repository_id, user_id, role) VALUES (?, ?, ?)", targetRepoID, ownerUserID, "owner")

	// 构造测试路由网络
	router := gin.New()
	router.Use(gin.Recovery())

	apiGroup := router.Group("/api/v1")
	{
		repoGroup := apiGroup.Group("/repos/:id", middleware.JWTAuthMiddleware())
		{
			repoGroup.POST("/merge-requests", middleware.RequireRepoRole("developer"), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"status":  "success",
					"message": "业务成功履约！",
				})
			})
		}
	}

	// ==========================================
	// 🔒 1. 拦截流测试：未授权黑客触发 403
	// ==========================================
	t.Run("恶意黑客横向越权创建合并请求->阻断返回403", func(t *testing.T) {
		hackerToken := generateMockJWT(hackerUserID)

		mockPayload := map[string]string{
			"title":         "攻击探测",
			"source_branch": "hacker-patch",
			"target_branch": "main",
		}
		jsonBytes, _ := json.Marshal(mockPayload)

		req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/repos/%d/merge-requests", targetRepoID), bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+hackerToken)

		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusForbidden, resp.Code, "防线失守！RBAC中间件未能拦截越权行为")
		assert.Contains(t, resp.Body.String(), "越权拦截：您无权访问该私有代码仓库", "应当返回权限阻断提示")
	})

	// ==========================================
	// 🌿 2. 正向流测试：Owner 合法放行 200
	// ==========================================
	t.Run("高权限Owner通过验证->绿灯放行返回200", func(t *testing.T) {
		ownerToken := generateMockJWT(ownerUserID)

		mockPayload := map[string]string{
			"title":         "正向业务版本迭代",
			"source_branch": "release-v1",
			"target_branch": "main",
		}
		jsonBytes, _ := json.Marshal(mockPayload)

		req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/repos/%d/merge-requests", targetRepoID), bytes.NewBuffer(jsonBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+ownerToken)

		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusOK, resp.Code, "合法请求未能通过权限校验")

		var bodyMap map[string]interface{}
		_ = json.Unmarshal(resp.Body.Bytes(), &bodyMap)
		assert.Equal(t, "success", bodyMap["status"])
	})

	// 清理现场
	t.Cleanup(func() {
		db.Exec("DELETE FROM repository_members WHERE repository_id = ?", targetRepoID)
		db.Exec("DELETE FROM repositories WHERE id = ?", targetRepoID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", ownerUserID, hackerUserID)
	})
}
