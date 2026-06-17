package api

import (
	"net/http"
	"strconv"

	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *RepoHandler) RenameBranchHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	oldName := c.Param("branch_name")
	var req struct {
		NewName string `json:"new_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error()); return
	}
	if err := h.repoService.RenameBranch(c.Request.Context(), uint(repoID), oldName, req.NewName); err != nil {
		response.Fail(c, 500, err.Error()); return
	}
	response.Success(c, "branch renamed")
}

func (h *RepoHandler) GetCommitFilesHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	hash := c.Param("hash")
	if hash == "" { response.Fail(c, 400, "commit hash required"); return }
	files, err := h.repoService.GetCommitFiles(c.Request.Context(), uint(repoID), hash)
	if err != nil { response.Fail(c, 500, err.Error()); return }
	response.Success(c, files)
}

func (h *RepoHandler) SetDefaultBranchHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		BranchName string `json:"branch_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error()); return
	}
	if err := h.repoService.SetDefaultBranch(c.Request.Context(), uint(repoID), req.BranchName); err != nil {
		response.Fail(c, 500, err.Error()); return
	}
	response.Success(c, "default branch updated")
}

func (h *RepoHandler) GetDefaultBranchHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	branch, err := h.repoService.GetDefaultBranch(c.Request.Context(), uint(repoID))
	if err != nil { response.Fail(c, 500, err.Error()); return }
	response.Success(c, gin.H{"default_branch": branch})
}

func (h *RepoHandler) StarRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	if err := h.repoService.StarRepo(c.Request.Context(), userID, uint(repoID)); err != nil {
		response.Fail(c, 500, err.Error()); return
	}
	response.Success(c, "starred")
}

func (h *RepoHandler) UnstarRepoHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	if err := h.repoService.UnstarRepo(c.Request.Context(), userID, uint(repoID)); err != nil {
		response.Fail(c, 500, err.Error()); return
	}
	response.Success(c, "unstarred")
}

func (h *FileHandler) MoveFileHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	fileID, _ := strconv.ParseUint(c.Param("file_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req struct {
		NewPath string `json:"new_path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error()); return
	}
	if err := h.fileService.MoveFile(c.Request.Context(), uint(repoID), uint(fileID), req.NewPath, userID); err != nil {
		response.Fail(c, 500, err.Error()); return
	}
	response.Success(c, "file moved")
}

func (h *FileHandler) DownloadZipHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		FileIDs []uint `json:"file_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	reader, err := h.fileService.DownloadFilesAsZip(c.Request.Context(), uint(repoID), req.FileIDs)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer reader.Close()
	c.Header("Content-Disposition", "attachment; filename=files.zip")
	c.DataFromReader(http.StatusOK, -1, "application/zip", reader, nil)
}

func (h *RepoHandler) UpsertSonarQubeConfigHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		BaseURL    string `json:"base_url" binding:"required"`
		ProjectKey string `json:"project_key" binding:"required"`
		AuthToken  string `json:"auth_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error()); return
	}
	if err := h.repoService.UpsertSonarQubeConfig(c.Request.Context(), uint(repoID), req.BaseURL, req.ProjectKey, req.AuthToken); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error()); return
	}
	response.Success(c, "sonarqube config updated")
}

func (h *RepoHandler) GetSonarQubeConfigHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	cfg, err := h.repoService.GetSonarQubeConfig(c.Request.Context(), uint(repoID))
	if err != nil {
		response.Fail(c, http.StatusNotFound, err.Error()); return
	}
	response.Success(c, cfg)
}