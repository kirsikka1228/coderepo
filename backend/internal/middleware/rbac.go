package middleware

import (
	"net/http"
	"strconv"

	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// 角色权限权重映射，权重越大权限越高
var roleWeights = map[string]int{
	"developer":  10,
	"maintainer": 20,
	"owner":      30,
}

// RequireRepoRole 🛡️ 仓库协同多租户核心中间件：强拦截未授权或越权行为
// minRole 传入要求的最低权限角色，例如 "developer"
func RequireRepoRole(minRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 JWT 上下文中提取当前操作的用户 ID
		userIDVal, exists := c.Get("current_user_id")
		if !exists {
			response.Fail(c, http.StatusUnauthorized, "鉴权失败：用户身份未确立")
			c.Abort()
			return
		}
		currentUserID := userIDVal.(uint)

		// 2. 从 URL 路径参数中提取绑定的仓库 :id
		repoIDStr := c.Param("id")
		if repoIDStr == "" {
			// 防御：若路径参数不是 :id，尝试从 Query 或 PostForm 中提取
			repoIDStr = c.Query("repo_id")
		}

		repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
		if err != nil || repoID == 0 {
			response.Fail(c, http.StatusBadRequest, "越权拦截：未检测到合法的仓库上下文要素")
			c.Abort()
			return
		}

		// 3. 严格预检：先查出该仓库的元数据（主要判断是否为公开仓库）
		var repo model.Repository
		if err := repository.DB.First(&repo, repoID).Error; err != nil {
			response.Fail(c, http.StatusNotFound, "该代码仓库已被封存或不存在")
			c.Abort()
			return
		}

		// 4. 协同矩阵审查：去数仓捞出该用户在仓库内的成员记录
		var member model.RepositoryMember
		err = repository.DB.Where("repository_id = ? AND user_id = ?", repoID, currentUserID).First(&member).Error

		// 5. 权限判定矩阵逻辑
		if err != nil {
			// A. 如果在成员表查不到记录，且仓库是私有的，直接报 403 阻断（防止通过猜测 ID 撞库）
			if repo.IsPrivate {
				response.Fail(c, http.StatusForbidden, "越权拦截：您无权访问该私有代码仓库")
				c.Abort()
				return
			}

			// B. 如果是公开仓库，且接口只需要基本的读权限（读操作一般要求最低是没限制或者 developer ），
			// 但这里如果是写操作，未加入成员的一律拒绝
			if minRole != "" {
				response.Fail(c, http.StatusForbidden, "权限不足：参与该仓库协同需先申请加入开发团队")
				c.Abort()
				return
			}
		}

		// 6. 权重比对：判断当前用户的角色权重是否达到了接口设定的最低门槛
		userWeight := roleWeights[member.Role]
		requiredWeight := roleWeights[minRole]

		if userWeight < requiredWeight {
			response.Fail(c, http.StatusForbidden, "越权拦截：您的协作权限级别不足，拒绝执行该敏感操作")
			c.Abort()
			return
		}

		// 7. 协同审查通过，将成员信息注入上下文，供下游业务层直接复用，免去二次查库
		c.Set("repo_member_role", member.Role)
		c.Next()
	}
}
