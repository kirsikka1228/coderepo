package api

import (
	"net/http"
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileService service.FileService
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
