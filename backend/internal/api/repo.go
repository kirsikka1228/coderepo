package api

import (
	"context" // ✨ 确保引入 context 包
	"net/http"
	"strconv"

	"gitua/internal/model" // ✨ 引入 model 包用于接收真实实体
	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// RepoServiceInterface 🎯 契约由使用者定义：让 Service 隐式实现接口，实现单测完美解耦
type RepoServiceInterface interface {
	CreateRepository(ctx context.Context, req service.CreateRepoReq) (*model.Repository, error)
	GetRepositoryBranches(ctx context.Context, repoID uint) ([]service.BranchResp, error)
	GetRepositoryCommits(ctx context.Context, repoID uint, branchName string, page, pageSize int) ([]service.CommitResp, error)
	GetRepositoryDiff(ctx context.Context, repoID uint, fromHashStr, toHashStr string) ([]service.DiffFileResp, error)
	ListRepositories(ctx context.Context, userID uint) ([]model.Repository, error)
	GetRepoByOwnerName(ctx context.Context, ownerName, repoName string) (*model.Repository, error)
	GetFileTree(ctx context.Context, repoID uint, branch, dirPath string) ([]service.FileEntry, error)
	GetFileBlob(ctx context.Context, repoID uint, branch, filePath string) ([]byte, error)
	DeleteRepository(ctx context.Context, repoID uint, userID uint) error
	RestoreRepository(ctx context.Context, repoID uint) error
	CreateBranch(ctx context.Context, repoID uint, branchName, baseRef string) error
	DeleteBranch(ctx context.Context, repoID uint, branchName string) error
	UpdateRepository(ctx context.Context, repoID uint, userID uint, req service.UpdateRepoReq) error
	CommitFile(ctx context.Context, repoID uint, userID uint, req service.CommitFileReq) error
	RenameBranch(ctx context.Context, repoID uint, oldName, newName string) error
	GetCommitFiles(ctx context.Context, repoID uint, hashStr string) ([]service.CommitFileEntry, error)
	SetDefaultBranch(ctx context.Context, repoID uint, branchName string) error
	GetDefaultBranch(ctx context.Context, repoID uint) (string, error)
	StarRepo(ctx context.Context, userID, repoID uint) error
	UnstarRepo(ctx context.Context, userID, repoID uint) error
	ListStarredRepos(ctx context.Context, userID uint) ([]model.Repository, error)
	UpsertSonarQubeConfig(ctx context.Context, repoID uint, baseURL, projectKey, authToken string) error
	GetSonarQubeConfig(ctx context.Context, repoID uint) (*model.RepoSonarQube, error)
	ForkRepository(ctx context.Context, sourceRepoID, targetUserID uint, newName string) (*model.Repository, error)
	IsStarred(ctx context.Context, userID, repoID uint) (bool, error)
}

type RepoHandler struct {
	repoService RepoServiceInterface // ✨ 核心防线：这里改用刚刚定义的接口，不再锁定具体 struct
}

// NewRepoHandler 🚀 工业级标准构造函数：支持生产环境传入真实 struct 指针，测试环境传入 Mock 对象
func NewRepoHandler(svc RepoServiceInterface) *RepoHandler {
	return &RepoHandler{
		repoService: svc,
	}
}

// CreateRepoHandler 🛡️ 安全网关：创建物理裸仓库
func (h *RepoHandler) CreateRepoHandler(c *gin.Context) {
	currentUserID := c.MustGet("current_user_id").(uint)

	var req service.CreateRepoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数校验不通过: "+err.Error())
		return
	}

	req.OwnerID = currentUserID

	repo, err := h.repoService.CreateRepository(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "409 Conflict: 您旗下已存在同名的代码仓库" {
			response.Fail(c, http.StatusConflict, err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, "创建代码仓库失败: "+err.Error())
		return
	}

	response.Success(c, repo)
}

// GetBranchesHandler 🌿 提取指定代码仓库的所有分支列表
func (h *RepoHandler) GetBranchesHandler(c *gin.Context) {
	// 1. 从 URL 路径参数中提取仓库 ID (例如: /repositories/:id/branches)
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	// 2. 调用服务层进行底层 Git 引用流式解析
	branches, err := h.repoService.GetRepositoryBranches(c.Request.Context(), uint(repoID))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "获取分支列表失败: "+err.Error())
		return
	}

	response.Success(c, branches)
}

// GetCommitsHandler 🌲 按分支名分页提取 Commit 提交历史树
func (h *RepoHandler) GetCommitsHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	// 1. 从 Query 参数中捞取分支锚定符与分页控制符
	branchName := c.Query("branch") // 可空，为空时服务层会自动锚定 HEAD 分支
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 2. 投递下游服务层流式分页裁剪器
	commits, err := h.repoService.GetRepositoryCommits(c.Request.Context(), uint(repoID), branchName, page, pageSize)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "获取提交历史失败: "+err.Error())
		return
	}

	response.Success(c, commits)
}

// GetRepoDiffHandler ⚙️ 核心网关：计算并吐出行级补丁数据流
func (h *RepoHandler) GetRepoDiffHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	repoID, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "不合法的仓库 ID 参数")
		return
	}

	// 1. 抓取 Query 传入的两个对比哈希锚点
	fromHash := c.Query("from")
	toHash := c.Query("to")

	if fromHash == "" || toHash == "" {
		response.Fail(c, http.StatusBadRequest, "请求失败：必须指定 from 和 to 的 Commit Hash 进行差异比对")
		return
	}

	// 2. 执行核心 Diff 算法
	diffData, err := h.repoService.GetRepositoryDiff(c.Request.Context(), uint(repoID), fromHash, toHash)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "比对代码差异失败: "+err.Error())
		return
	}

	// 3. 返回结构化补丁，供前端 Monaco Diff 渲染器直接消费
	response.Success(c, diffData)
}

// DeleteRepoHandler soft-deletes a repository. Only the owner can trigger this.
func (h *RepoHandler) DeleteRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)

	if err := h.repoService.DeleteRepository(c.Request.Context(), uint(repoID), userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "repository deleted, will be permanently removed after 15 days")
}

// RestoreRepoHandler restores a soft-deleted repository.
func (h *RepoHandler) RestoreRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.repoService.RestoreRepository(c.Request.Context(), uint(repoID)); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "repository restored")
}

// ListRepositoriesHandler lists all repositories accessible to the current user
func (h *RepoHandler) ListRepositoriesHandler(c *gin.Context) {
	userID := c.MustGet("current_user_id").(uint)
	if c.Query("starred") == "true" {
		repos, err := h.repoService.ListStarredRepos(c.Request.Context(), userID)
		if err != nil { response.Fail(c, http.StatusInternalServerError, err.Error()); return }
		response.Success(c, repos)
		return
	}
	repos, err := h.repoService.ListRepositories(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, repos)
}

// GetRepoByNameHandler resolves a repository by owner nickname and repo name
func (h *RepoHandler) GetRepoByNameHandler(c *gin.Context) {
	ownerName := c.Query("owner")
	repoName := c.Query("name")
	if ownerName == "" || repoName == "" {
		response.Fail(c, http.StatusBadRequest, "owner and name query params required")
		return
	}
	repo, err := h.repoService.GetRepoByOwnerName(c.Request.Context(), ownerName, repoName)
	if err != nil {
		response.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, repo)
}

// GetFileTreeHandler returns the file tree at the given path in a repository
func (h *RepoHandler) GetFileTreeHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	branch := c.Query("branch")
	dirPath := c.Query("path")
	entries, err := h.repoService.GetFileTree(c.Request.Context(), uint(repoID), branch, dirPath)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, entries)
}

// GetFileBlobHandler returns the raw content of a file in a repository
func (h *RepoHandler) GetFileBlobHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	branch := c.Query("branch")
	filePath := c.Query("path")
	data, err := h.repoService.GetFileBlob(c.Request.Context(), uint(repoID), branch, filePath)
	if err != nil {
		response.Fail(c, http.StatusNotFound, err.Error())
		return
	}
	c.Data(http.StatusOK, "text/plain; charset=utf-8", data)
}

// CreateBranchHandler handles POST /repositories/:id/branches
func (h *RepoHandler) CreateBranchHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		BranchName string `json:"branch_name" binding:"required"`
		BaseRef    string `json:"base_ref" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	if err := h.repoService.CreateBranch(c.Request.Context(), uint(repoID), req.BranchName, req.BaseRef); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "branch created")
}

// DeleteBranchHandler handles DELETE /repositories/:id/branches/:branch_name
func (h *RepoHandler) DeleteBranchHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	branchName := c.Param("branch_name")
	if err := h.repoService.DeleteBranch(c.Request.Context(), uint(repoID), branchName); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "branch deleted")
}

// UpdateRepoHandler handles PUT /repositories/:id
func (h *RepoHandler) UpdateRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req service.UpdateRepoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	if err := h.repoService.UpdateRepository(c.Request.Context(), uint(repoID), userID, req); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "repository updated")
}

// CommitFileHandler handles POST /repositories/:id/commit
func (h *RepoHandler) CommitFileHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req service.CommitFileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	if err := h.repoService.CommitFile(c.Request.Context(), uint(repoID), userID, req); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "file committed")
}

// ForkRepoHandler handles POST /:id/fork
func (h *RepoHandler) ForkRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req struct{ Name string `json:"name"` }
	c.ShouldBindJSON(&req)
	if req.Name == "" { response.Fail(c, 400, "name required"); return }
	repo, err := h.repoService.ForkRepository(c.Request.Context(), uint(repoID), userID, req.Name)
	if err != nil { response.Fail(c, 500, err.Error()); return }
	response.Success(c, repo)
}

// CheckStarHandler handles GET /:id/star
func (h *RepoHandler) CheckStarHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	starred, _ := h.repoService.IsStarred(c.Request.Context(), userID, uint(repoID))
	response.Success(c, gin.H{"starred": starred})
}
