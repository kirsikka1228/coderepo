package middleware

import (
	"net/http"
	"strings"

	"gitua/internal/config"
	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuthMiddleware 工业级 JWT 拦截器
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 HTTP Header 中抓取 Authorization 凭证
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, http.StatusUnauthorized, "请求未携带认证凭证(Token)")
			c.Abort() // 🛡️ 强行阻断后续的 Handler 执行
			return
		}

		// 2. 校验 HTTP 规定的 Bearer 格式契约
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.Fail(c, http.StatusUnauthorized, "认证凭证格式不合法(必须为 Bearer 格式)")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 🎯 核心解包：利用签发时的同一把 Secret 密钥解密还原声明 (Claims)
		claims := &service.CustomClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.GlobalConfig.JWT.Secret), nil
		})

		// 4. 判定令牌时效性与合法性
		if err != nil || !token.Valid {
			response.Fail(c, http.StatusUnauthorized, "身份令牌已失效或不合法")
			c.Abort()
			return
		}

		// 5. ✨ 顺水推舟：将解析出来的超核心 UserID 注入到 Gin 的上下文变量中
		c.Set("current_user_id", claims.UserID)

		// 放行，让请求流向下一个业务 Handler
		c.Next()
	}
}
