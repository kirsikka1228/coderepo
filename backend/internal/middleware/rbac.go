package middleware

import (
	"net/http"
	"strconv"

	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// 定义角色权限权重，值越大权限越高
var roleWeights = map[string]int{
	"reporter":   5,
	"developer":  10,
	"maintainer": 20,
	"owner":      30,
}

// RequireRepoRole 🛡️ 仓库协同多租户核心中间件：强拦截未授权或越权行为
// minRole: 该接口要求的最低权限角色，如 "developer"；若允许公开仓库匿名只读，则传入 ""
func RequireRepoRole(minRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 JWT 安全上下文中提取当前操作的用户 ID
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
			repoIDStr = c.Query("repo_id")
		}

		repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
		if err != nil || repoID == 0 {
			response.Fail(c, http.StatusBadRequest, "越权拦截：未检测到合法的仓库上下文要素")
			c.Abort()
			return
		}

		// 3. 严格预检：检索仓库元数据，获取可见性状态
		var repo model.Repository
		if err := repository.DB.First(&repo, repoID).Error; err != nil {
			response.Fail(c, http.StatusNotFound, "该代码仓库已被封存或不存在")
			c.Abort()
			return
		}

		// 4. 协同矩阵审查：捞出当前用户在该仓库内的成员记录
		var member model.RepositoryMember
		memberErr := repository.DB.Where("repository_id = ? AND user_id = ?", repoID, currentUserID).First(&member).Error

		// 5. 多租户隔离权限判定矩阵
		if memberErr != nil {
			// A. 如果在成员表中查无此人，且仓库是私有的，执行冷酷阻断（防撞库探测）
			if repo.IsPrivate {
				response.Fail(c, http.StatusForbidden, "越权拦截：您无权访问该私有代码仓库")
				c.Abort()
				return
			}

			// B. 如果是公开仓库，但该接口需要特定权限（非公开读接口），则予以拒绝
			if minRole != "" {
				response.Fail(c, http.StatusForbidden, "权限不足：参与该仓库协同需先申请加入开发团队")
				c.Abort()
				return
			}

			// C. 如果是公开仓库且 minRole 为空，说明是公共只读接口，允许无成员记录放行
			c.Next()
			return
		}

		// 6. 权重比对：判断当前用户的角色权重是否达到了接口设定的最低门槛
		userWeight := roleWeights[member.Role]
		requiredWeight := roleWeights[minRole]

		if userWeight < requiredWeight {
			response.Fail(c, http.StatusForbidden, "越权拦截：您的协作权限级别不足，拒绝执行该敏感操作")
			c.Abort()
			return
		}

		// 7. 注入协同上下文，供下游业务层复用，免去重复查库
		c.Set("repo_member_role", member.Role)
		c.Next()
	}
}
