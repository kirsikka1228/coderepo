package middleware_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"gitua/internal/middleware"
	"gitua/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupRBACMockDB 初始化 sqlmock 并强行注入全局 repository.DB 单例
func setupRBACMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("无法开启 sqlmock 独立测试桩: %s", err)
	}

	dialector := postgres.New(postgres.Config{
		Conn: sqlDB,
	})

	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("无法绑定 GORM 虚拟引擎: %s", err)
	}

	// 🛡️ 注入核心依赖
	repository.DB = gormDB
	return mock, sqlDB
}

// SetupTestRBACRouter 构建带有中间件拦截的闭环跑道
func SetupTestRBACRouter(minRole string, injectUserID interface{}, repoIDParam string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/api/v1/repos/:id/test", func(c *gin.Context) {
		// 先行前置注入 JWT 解包身份上下文 (模拟真实流水线)
		if injectUserID != nil {
			c.Set("current_user_id", injectUserID)
		}
		c.Next()
	}, middleware.RequireRepoRole(minRole), func(c *gin.Context) {
		// 终点哑接口：通关后才会触发
		c.JSON(http.StatusOK, gin.H{"status": "pass_through"})
	})

	return r
}

// ============================================================================
// 🎯 纵向越权、租户隔离、RBAC 矩阵 自动化全覆盖用例
// ============================================================================

// 1. 测试防线一：JWT 上下文由于某种原因缺失导致身份未确立
func TestRequireRepoRole_MissingUserID(t *testing.T) {
	router := SetupTestRBACRouter("developer", nil, "100")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "鉴权失败：用户身份未确立")
}

// 2. 测试防线二：路径参数非法（非数字），拒绝解析
func TestRequireRepoRole_InvalidRepoID(t *testing.T) {
	router := SetupTestRBACRouter("developer", uint(42), "abc")
	w := httptest.NewRecorder()
	// 故意往路径中填入非数字 abc
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/abc/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "越权拦截：未检测到合法的仓库上下文要素")
}

// 3. 测试防线三：探针扫描测试 —— 仓库被软删除或根本不存在
func TestRequireRepoRole_RepoNotFound(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	// 模拟 GORM 去查 repositories 表返回未找到记录
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).
		WithArgs(100, 1). // 1 为 LIMIT 1
		WillReturnError(gorm.ErrRecordNotFound)

	router := SetupTestRBACRouter("developer", uint(42), "100")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "该代码仓库已被封存或不存在")
}

// 4. 测试防线四 A 场景：私有代码仓库，但当前用户完全不是里面的协同成员（冷酷横向阻断）
func TestRequireRepoRole_PrivateRepoNoMember(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	// 打桩：仓库存在，且 IsPrivate = true
	repoRows := sqlmock.NewRows([]string{"id", "is_private"}).AddRow(uint(100), true)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)

	// 打桩：去协同表查这个人，返回查无此人
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(100, 42, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	router := SetupTestRBACRouter("developer", uint(42), "100")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "越权拦截：您无权访问该私有代码仓库")
}

// 5. 测试防线四 B 场景（一）：公开代码仓库，非成员匿名访问，但接口要求最低为 "developer" 权限
func TestRequireRepoRole_PublicRepoAnonymousButRequiredRole(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	// 打桩：仓库存在，且 IsPrivate = false (公开)
	repoRows := sqlmock.NewRows([]string{"id", "is_private"}).AddRow(uint(100), false)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)

	// 打桩：非协同数表成员
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnError(gorm.ErrRecordNotFound)

	router := SetupTestRBACRouter("developer", uint(42), "100") // 要求必须是 developer
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "权限不足：参与该仓库协同需先申请加入开发团队")
}

// 6. 测试防线四 B 场景（二）：公开代码仓库，非成员匿名只读访问，且接口允许公开匿名（minRole == ""）—— 应当大开绿灯放行
func TestRequireRepoRole_PublicRepoAnonymousAndAllowRead(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	repoRows := sqlmock.NewRows([]string{"id", "is_private"}).AddRow(uint(100), false)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnError(gorm.ErrRecordNotFound)

	router := SetupTestRBACRouter("", uint(42), "100") // minRole 传空，意为公开匿名只读接口
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "pass_through") // 成功过关触达哑业务层
}

// 7. 测试防线五 A 场景：用户是成员，但他的角色权重低于接口要求（如：拿 reporter 强行调用要求 developer 的接口）
func TestRequireRepoRole_WeightNotEnough(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	repoRows := sqlmock.NewRows([]string{"id", "is_private"}).AddRow(uint(100), true)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)

	// 打桩：查到了协同记录，但是该用户只是一个只读的 "reporter"
	memberRows := sqlmock.NewRows([]string{"id", "repository_id", "user_id", "role"}).
		AddRow(uint(1), uint(100), uint(42), "reporter")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	router := SetupTestRBACRouter("developer", uint(42), "100") // 接口要 developer 权重(10)，用户只有 reporter(5)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "越权拦截：您的协作权限级别不足，拒绝执行该敏感操作")
}

// 8. 测试防线五 B 场景：至暗闭环绿灯！用户拥有合法且对齐的权重（如：maintainer 调用 developer 要求的接口）
func TestRequireRepoRole_AccessGranted(t *testing.T) {
	mock, sqlDB := setupRBACMockDB(t)
	defer sqlDB.Close()

	repoRows := sqlmock.NewRows([]string{"id", "is_private"}).AddRow(uint(100), true)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)

	// 打桩：用户是高级别的 "maintainer" (权重 20)
	memberRows := sqlmock.NewRows([]string{"id", "repository_id", "user_id", "role"}).
		AddRow(uint(1), uint(100), uint(42), "maintainer")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	router := SetupTestRBACRouter("developer", uint(42), "100") // 接口要 10 权重，用户带了 20 权重，碾压通关
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/repos/100/test", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "pass_through")
}
