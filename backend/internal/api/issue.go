package api

import (
	"strconv"

	"gitua/internal/service"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type IssueHandler struct {
	issueService *service.IssueService
}

func NewIssueHandler(svc *service.IssueService) *IssueHandler {
	return &IssueHandler{issueService: svc}
}

func (h *IssueHandler) CreateIssue(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("current_user_id").(uint)
	var req service.CreateIssueReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	issue, err := h.issueService.CreateIssue(c.Request.Context(), uint(repoID), userID, req)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, issue)
}

func (h *IssueHandler) ListIssues(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	status := c.DefaultQuery("status", "")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	issues, err := h.issueService.ListIssues(c.Request.Context(), uint(repoID), status, page, pageSize)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, issues)
}

func (h *IssueHandler) CloseIssue(c *gin.Context) {
	repoID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	issueID, _ := strconv.ParseUint(c.Param("issue_id"), 10, 64)
	if err := h.issueService.UpdateIssueStatus(c.Request.Context(), uint(repoID), uint(issueID), "closed"); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, "issue closed")
}
