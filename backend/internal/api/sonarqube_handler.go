package api

import (
	"net/http"
	"strconv"

	"gitua/internal/config"
	"gitua/internal/sonarqube"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// SonarQubeIssuesHandler returns code quality issues for a repository
func SonarQubeIssuesHandler(c *gin.Context) {
	repoIDStr := c.Param("id")
	if repoIDStr == "" {
		repoIDStr = c.Query("repo_id")
	}
	_, err := strconv.ParseUint(repoIDStr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid repo id")
		return
	}

	cfg := config.GlobalConfig.SonarQube
	if cfg.BaseURL == "" {
		response.Fail(c, http.StatusServiceUnavailable, "SonarQube not configured")
		return
	}

	projectKey := c.DefaultQuery("project_key", "gitua:repo:"+repoIDStr)
	sq := sonarqube.NewClient(cfg.BaseURL, cfg.AuthToken)
	issues, err := sq.GetIssues(projectKey)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, issues)
}