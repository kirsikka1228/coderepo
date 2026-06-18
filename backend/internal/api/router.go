package api

import (
	"gitua/internal/middleware"
	"gitua/internal/service"

	"time"
	"github.com/gin-gonic/gin"
)

// RouterConfig 强类型包装所有路由初始化所需的外部 Service 契约依赖
type RouterConfig struct {
	AuthSvc    service.AuthService
	FileSvc    service.FileService
	RepoSvc    RepoServiceInterface
	MemberSvc  MemberServiceInterface
	MRSvc      MRServiceInterface
	ReleaseSvc ReleaseServiceInterface
	WebhookSvc WebhookServiceInterface
	SSHKeySvc  SSHKeyServiceInterface
	IssueSvc   *service.IssueService
	GitHandler *GitHTTPHandler // Git Smart HTTP 协议处理器
}

// SetupRouter 统一装配生命周期与中间件网络
func SetupRouter(cfg RouterConfig) *gin.Engine {
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// 🔗 Git HTTP Smart Protocol —— 注册在根层级，不在 /api/v1 下
	if cfg.GitHandler != nil {
		r.GET("/:owner/:repo/info/refs", cfg.GitHandler.GetInfoRefs)
		r.POST("/:owner/:repo/git-upload-pack", cfg.GitHandler.PostUploadPack)
		r.POST("/:owner/:repo/git-receive-pack", cfg.GitHandler.PostReceivePack)
	}

	// 通过构造器显式注入，杜绝 nil 隐患
	authHandler := &AuthHandler{authService: cfg.AuthSvc}
	fileHandler := &FileHandler{fileService: cfg.FileSvc}
	repoHandler := NewRepoHandler(cfg.RepoSvc)
	memberHandler := NewMemberHandler(cfg.MemberSvc)
	mrHandler := NewMRHandler(cfg.MRSvc)
	autoHandler := NewAutomationHandler(cfg.ReleaseSvc, cfg.WebhookSvc)
	sshKeyHandler := NewSSHKeyHandler(cfg.SSHKeySvc)
	issueHandler := NewIssueHandler(cfg.IssueSvc)

	v1 := r.Group("/api/v1")
	{
		// 🔓 A. 开放接口：登录与注册
		authGroup := v1.Group("/auth")
		authGroup.Use(middleware.RateLimit(30, 1*time.Minute))
		{
			authGroup.POST("/register", authHandler.RegisterHandler)
			authGroup.POST("/login", authHandler.LoginHandler)
		authGroup.POST("/refresh", authHandler.RefreshHandler)
		}

		// SonarQube webhook callback - public endpoint, outside auth group
		v1.POST("/callbacks/sonarqube", SonarQubeCallbackHandler)

		// 🔐 B. 登录认证沙箱
		repoGroup := v1.Group("/repositories")
		repoGroup.Use(middleware.JWTAuthMiddleware())
		{
			// 创建仓库
			repoGroup.POST("", repoHandler.CreateRepoHandler)
			repoGroup.GET("", repoHandler.ListRepositoriesHandler)
			repoGroup.GET("/lookup", repoHandler.GetRepoByNameHandler)
			repoGroup.DELETE("/:id", middleware.RequireRepoRole("owner"), repoHandler.DeleteRepoHandler)
			repoGroup.POST("/:id/restore", middleware.RequireRepoRole("owner"), repoHandler.RestoreRepoHandler)

			// 🛡️ C. 租户隔离核心沙箱（只挂载你源码中真实存在的 Handler 方法）

			// Repo 相关（对齐 repo.go 真实方法名）
			repoGroup.GET("/:id/branches", middleware.RequireRepoRole("reporter"), repoHandler.GetBranchesHandler)
			repoGroup.GET("/:id/commits", middleware.RequireRepoRole("reporter"), repoHandler.GetCommitsHandler)
			repoGroup.GET("/:id/commits/:hash/files", middleware.RequireRepoRole("reporter"), repoHandler.GetCommitFilesHandler)
			repoGroup.GET("/:id/diff", middleware.RequireRepoRole("reporter"), repoHandler.GetRepoDiffHandler)

			// 成员管理相关（对齐 member.go 真实方法名）
			repoGroup.GET("/:id/members", middleware.RequireRepoRole("reporter"), memberHandler.ListMembersHandler)
			repoGroup.POST("/:id/members", middleware.RequireRepoRole("maintainer"), memberHandler.AddMemberHandler)
			repoGroup.DELETE("/:id/members/:user_id", middleware.RequireRepoRole("maintainer"), memberHandler.RemoveMemberHandler)
			repoGroup.PUT("/:id/members/:user_id", middleware.RequireRepoRole("maintainer"), memberHandler.UpdateMemberRoleHandler)

			// MR 相关（对齐 mr.go 真实方法名，移除了不存在的 Merge 路由）
			repoGroup.POST("/:id/mrs", middleware.RequireRepoRole("developer"), mrHandler.CreateMRHandler)
			repoGroup.GET("/:id/mrs", middleware.RequireRepoRole("reporter"), mrHandler.GetMRListHandler)
			repoGroup.GET("/:id/mrs/:mr_id", middleware.RequireRepoRole("reporter"), mrHandler.GetMRDetailHandler)
			repoGroup.POST("/:id/protections", middleware.RequireRepoRole("maintainer"), mrHandler.SetProtectionHandler)
		repoGroup.POST("/:id/mrs/:mr_id/force-merge", middleware.RequireRepoRole("maintainer"), mrHandler.ForceMergeMRHandler)
			repoGroup.POST("/:id/mrs/:mr_id/merge", middleware.RequireRepoRole("maintainer"), mrHandler.MergeMRHandler)
		repoGroup.PUT("/:id/mrs/:mr_id/close", middleware.RequireRepoRole("developer"), mrHandler.CloseMRHandler)
		repoGroup.DELETE("/:id/mrs/:mr_id", middleware.RequireRepoRole("maintainer"), mrHandler.DeleteMRHandler)

		// Issues
		repoGroup.POST("/:id/issues", middleware.RequireRepoRole("reporter"), issueHandler.CreateIssue)
		repoGroup.GET("/:id/issues", middleware.RequireRepoRole("reporter"), issueHandler.ListIssues)
	repoGroup.PUT("/:id/issues/:issue_id/close", middleware.RequireRepoRole("developer"), issueHandler.CloseIssue)

			// 大文件断点续传相关（对齐 file.go 真实方法名：UploadChunk 没有 Handler 后缀，且移除了不存在的 tree/blob 路由）
			repoGroup.GET("/:id/tree", middleware.RequireRepoRole("reporter"), repoHandler.GetFileTreeHandler)
		
		// Branch operations
		repoGroup.POST("/:id/branches", middleware.RequireRepoRole("developer"), repoHandler.CreateBranchHandler)
		repoGroup.DELETE("/:id/branches/:branch_name", middleware.RequireRepoRole("maintainer"), repoHandler.DeleteBranchHandler)
			repoGroup.PUT("/:id/branches/:branch_name", middleware.RequireRepoRole("maintainer"), repoHandler.RenameBranchHandler)

		// Repository settings
		repoGroup.PUT("/:id", middleware.RequireRepoRole("owner"), repoHandler.UpdateRepoHandler)
			repoGroup.GET("/:id/default-branch", middleware.RequireRepoRole("reporter"), repoHandler.GetDefaultBranchHandler)
			repoGroup.PUT("/:id/default-branch", middleware.RequireRepoRole("maintainer"), repoHandler.SetDefaultBranchHandler)
		repoGroup.POST("/:id/star", middleware.RequireRepoRole("reporter"), repoHandler.StarRepoHandler)
		repoGroup.DELETE("/:id/star", middleware.RequireRepoRole("reporter"), repoHandler.UnstarRepoHandler)
		repoGroup.GET("/:id/star", middleware.RequireRepoRole("reporter"), repoHandler.CheckStarHandler)
			repoGroup.POST("/:id/fork", middleware.RequireRepoRole("reporter"), repoHandler.ForkRepoHandler)

		// Web IDE commit
		repoGroup.POST("/:id/commit", middleware.RequireRepoRole("developer"), repoHandler.CommitFileHandler)

		repoGroup.GET("/:id/blob", middleware.RequireRepoRole("reporter"), repoHandler.GetFileBlobHandler)

		repoGroup.POST("/:id/files/init", middleware.RequireRepoRole("developer"), fileHandler.InitUploadHandler)
			repoGroup.POST("/:id/files/chunk", middleware.RequireRepoRole("developer"), fileHandler.UploadPartHandler)
			
		repoGroup.POST("/:id/dirs", middleware.RequireRepoRole("developer"), fileHandler.CreateDirHandler)
		repoGroup.DELETE("/:id/files/:file_id", middleware.RequireRepoRole("developer"), fileHandler.DeleteFileHandler)
		repoGroup.PUT("/:id/files/:file_id/rename", middleware.RequireRepoRole("developer"), fileHandler.RenameFileHandler)
			repoGroup.PUT("/:id/files/:file_id/move", middleware.RequireRepoRole("developer"), fileHandler.MoveFileHandler)
			repoGroup.POST("/:id/files/download-zip", middleware.RequireRepoRole("reporter"), fileHandler.DownloadZipHandler)
		repoGroup.GET("/:id/files/:file_id/download", middleware.RequireRepoRole("reporter"), fileHandler.DownloadFileHandler)

		repoGroup.POST("/:id/files/complete", middleware.RequireRepoRole("developer"), fileHandler.CompleteUploadHandler)

			// 自动化相关（对齐 automation.go 真实方法名）
			repoGroup.POST("/:id/releases", middleware.RequireRepoRole("maintainer"), autoHandler.CreateReleaseHandler)
			repoGroup.GET("/:id/releases", middleware.RequireRepoRole("reporter"), autoHandler.ListReleasesHandler)
		repoGroup.DELETE("/:id/releases/:release_id", middleware.RequireRepoRole("maintainer"), autoHandler.DeleteReleaseHandler)
			repoGroup.POST("/:id/webhooks", middleware.RequireRepoRole("maintainer"), autoHandler.AddWebhookHandler)
			repoGroup.GET("/:id/webhooks", middleware.RequireRepoRole("maintainer"), autoHandler.ListWebhooksHandler)
			repoGroup.GET("/:id/sonarqube/issues", middleware.RequireRepoRole("reporter"), SonarQubeIssuesHandler)
			repoGroup.PUT("/:id/sonarqube-config", middleware.RequireRepoRole("maintainer"), repoHandler.UpsertSonarQubeConfigHandler)
			repoGroup.GET("/:id/sonarqube-config", middleware.RequireRepoRole("maintainer"), repoHandler.GetSonarQubeConfigHandler)
		}

		// 🔑 D. 用户自服务专区（受 JWT 保护，对齐 ssh_key.go 真实方法名）
		userProtectedGroup := v1.Group("/users")
		userProtectedGroup.Use(middleware.JWTAuthMiddleware())
		{
			userProtectedGroup.PUT("/profile", authHandler.UpdateProfileHandler)
			userProtectedGroup.POST("/ssh_keys", sshKeyHandler.AddSSHKeyHandler)
			userProtectedGroup.GET("/ssh_keys", sshKeyHandler.ListSSHKeysHandler)
		}
	}

	return r
}
