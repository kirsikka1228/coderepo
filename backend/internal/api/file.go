package api

import (
	"fmt"
	"net/http"
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileService service.FileService
}

// NewFileHandler creates a FileHandler with injected FileService
func NewFileHandler(svc service.FileService) *FileHandler {
	return &FileHandler{fileService: svc}
}


// InitUploadHandler 处理分块上传的初始化与秒传预检请求（已注入租户隔离）
func (h *FileHandler) InitUploadHandler(c *gin.Context) {
	// 1. 从 JWT 中间件上下文中提取绝对合法的当前用户 ID
	currentUserID := c.MustGet("current_user_id").(uint)

	var req service.UploadInitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数校验不通过: "+err.Error())
		return
	}

	// 2. 将安全上下文绑定至请求体
	req.CurrentUserID = currentUserID

	resp, err := h.fileService.InitializeUpload(c.Request.Context(), req)
	if err != nil {
		// 如果是权限不足，可以精准识别拦截
		if err.Error() == "403 Forbidden: 您没有对该仓库的写入权限" {
			response.Fail(c, http.StatusForbidden, err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, "服务器处理上传初始化失败: "+err.Error())
		return
	}

	response.Success(c, resp)
}

// UploadPartHandler 接收高并发的纯二进制切片流并进行安全越权校验后转发
func (h *FileHandler) UploadPartHandler(c *gin.Context) {
	// 1. 获取防越权核心凭证
	currentUserID := c.MustGet("current_user_id").(uint)

	uploadID := c.Query("upload_id")
	chunkNumberStr := c.Query("chunk_number")

	if uploadID == "" || chunkNumberStr == "" {
		response.Fail(c, http.StatusBadRequest, "缺少核心参数 upload_id 或 chunk_number")
		return
	}

	chunkNumber, err := strconv.Atoi(chunkNumberStr)
	if err != nil || chunkNumber <= 0 {
		response.Fail(c, http.StatusBadRequest, "不合法的分块序号 chunk_number")
		return
	}

	partBody := c.Request.Body
	partSize := c.Request.ContentLength

	if partSize <= 0 {
		response.Fail(c, http.StatusBadRequest, "当前上传切片大小不能为 0 或未指定 Content-Length")
		return
	}

	// 2. 投递业务层（透传 currentUserID 进行切片级越权防范）
	err = h.fileService.UploadChunk(c.Request.Context(), currentUserID, uploadID, chunkNumber, partBody, partSize)
	if err != nil {
		if err.Error() == "403 Forbidden: 您没有对该仓库的写入权限" {
			response.Fail(c, http.StatusForbidden, err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"chunk_number": chunkNumber, "status": "uploaded"})
}

// CompleteUploadHandler 响应前端，合并所有切片完成断点续传（已注入租户隔离）
func (h *FileHandler) CompleteUploadHandler(c *gin.Context) {
	currentUserID := c.MustGet("current_user_id").(uint)

	var req service.UploadCompleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请求参数校验不通过: "+err.Error())
		return
	}

	// 透传防越权用户凭证
	err := h.fileService.CompleteUpload(c.Request.Context(), currentUserID, req)
	if err != nil {
		if err.Error() == "403 Forbidden: 您没有对该仓库的写入权限" {
			response.Fail(c, http.StatusForbidden, err.Error())
			return
		}
		response.Fail(c, http.StatusInternalServerError, "合并文件失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"status": "file upload completed successfully"})
}

// CreateDirHandler handles POST /repositories/:id/dirs
func (h *FileHandler) CreateDirHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req struct {
		Branch  string `json:"branch"`
		DirPath string `json:"dir_path"`
		DirName string `json:"dir_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	if err := h.fileService.CreateDir(c.Request.Context(), uint(repoID), req.Branch, req.DirPath, req.DirName, userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "directory created")
}

// DeleteFileHandler handles DELETE /repositories/:id/files/:file_id
func (h *FileHandler) DeleteFileHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	fileID, _ := strconv.ParseUint(c.Param("file_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	if err := h.fileService.DeleteFile(c.Request.Context(), uint(repoID), uint(fileID), userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "file deleted")
}

// RenameFileHandler handles PUT /repositories/:id/files/:file_id/rename
func (h *FileHandler) RenameFileHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	fileID, _ := strconv.ParseUint(c.Param("file_id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req struct {
		NewName string `json:"new_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	if err := h.fileService.RenameFile(c.Request.Context(), uint(repoID), uint(fileID), req.NewName, userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "file renamed")
}

// DownloadFileHandler handles GET /repositories/:id/files/:file_id/download
func (h *FileHandler) DownloadFileHandler(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	fileID, _ := strconv.ParseUint(c.Param("file_id"), 10, 64)
	reader, fileName, err := h.fileService.DownloadFile(c.Request.Context(), uint(repoID), uint(fileID))
	if err != nil {
		response.Fail(c, 404, err.Error())
		return
	}
	defer reader.Close()
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	c.DataFromReader(200, -1, "application/octet-stream", reader, nil)
}
