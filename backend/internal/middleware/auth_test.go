package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gitua/internal/config"
	"gitua/internal/middleware"
	"gitua/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func SetupMiddlewareRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 初始化全局密钥
	config.GlobalConfig = &config.Config{}
	config.GlobalConfig.JWT.Secret = "middleware_super_secret"

	// 注册待测中间件，并附加一个成功通关后的哑业务 Handler
	r.Use(middleware.JWTAuthMiddleware())
	r.GET("/api/v1/protected/resource", func(c *gin.Context) {
		// 正常通关后，可以从上下文中提出 current_user_id
		userID, exists := c.Get("current_user_id")
		if exists {
			c.JSON(http.StatusOK, gin.H{"user_id": userID, "status": "access_granted"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "context missing user_id"})
		}
	})
	return r
}

// TestMiddleware_MissingHeader 测试：完全缺失 Authorization 头
func TestMiddleware_MissingHeader(t *testing.T) {
	router := SetupMiddlewareRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/resource", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "请求未携带认证凭证(Token)")
}

// TestMiddleware_InvalidFormat 测试：携带了凭证但格式未遵循 Bearer 规范
func TestMiddleware_InvalidFormat(t *testing.T) {
	router := SetupMiddlewareRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/resource", nil)
	// 恶意设置格式不合法的 Head
	req.Header.Set("Authorization", "Basic dGVzdDp0ZXN0")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "认证凭证格式不合法")
}

// TestMiddleware_TokenExpired 测试：Token 已过期
func TestMiddleware_TokenExpired(t *testing.T) {
	router := SetupMiddlewareRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/resource", nil)

	// 构造一个 1 小时前就已经过期的 Token 声明
	claims := &service.CustomClaims{
		UserID: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	expiredStr, _ := token.SignedString([]byte("middleware_super_secret"))

	req.Header.Set("Authorization", "Bearer "+expiredStr)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "身份令牌已失效或不合法")
}

// TestMiddleware_PassAndContextInjected 测试：完全合法的 Token 顺利通过中间件，且成功在上下文注入了 user_id
func TestMiddleware_PassAndContextInjected(t *testing.T) {
	router := SetupMiddlewareRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/resource", nil)

	// 构造合法的未来 2 小时后过期的标准 Token
	claims := &service.CustomClaims{
		UserID: 88,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	validStr, _ := token.SignedString([]byte("middleware_super_secret"))

	req.Header.Set("Authorization", "Bearer "+validStr)

	router.ServeHTTP(w, req)

	// 断言：通关成功，HTTP 200，且成功拿到注入上下文的 user_id 为 88
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"user_id":88`)
	assert.Contains(t, w.Body.String(), `"status":"access_granted"`)
}

// TestMiddleware_WrongSecret 测试：黑客使用伪造的、非系统合法的 JWT Secret 签名令牌，预期被严厉拦截
func TestMiddleware_WrongSecret(t *testing.T) {
	router := SetupMiddlewareRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/resource", nil)

	// 1. 构造一个时间合法、用户 ID 合法，但使用黑客私自伪造密钥签名的 Token
	claims := &service.CustomClaims{
		UserID: 999, // 企图越权访问系统
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 🧠 故意使用恶意的 "evil_secret_key_xyz" 进行签名
	hackerStr, _ := token.SignedString([]byte("evil_secret_key_xyz"))

	req.Header.Set("Authorization", "Bearer "+hackerStr)

	// 2. 触发拦截流量
	router.ServeHTTP(w, req)

	// 严格断言：签名不对，系统必须铁腕拦截，返回 401 且提示令牌不合法
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "身份令牌已失效或不合法")
}
