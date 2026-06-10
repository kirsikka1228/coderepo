package api

import (
	"net/http"

	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// SonarQubeWebhookPayload represents the webhook callback from SonarQube
type SonarQubeWebhookPayload struct {
	ServerURL  string                   `json:"serverUrl"`
	TaskID     string                   `json:"taskId"`
	Status     string                   `json:"status"`     // SUCCESS, FAILED
	Branch     map[string]interface{}   `json:"branch"`
	QualityGate map[string]interface{}  `json:"qualityGate"`
	Properties map[string]interface{}   `json:"properties"`
}

// SonarQubeCallbackHandler receives SonarQube scan-complete webhooks
func SonarQubeCallbackHandler(c *gin.Context) {
	var payload SonarQubeWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid webhook payload")
		return
	}

	// Update quality gate status based on callback
	gateStatus := "passed"
	if qg, ok := payload.QualityGate["status"].(string); ok && qg != "OK" {
		gateStatus = "failed"
	}

	// Find and update the matching QualityGate record
	var gate model.QualityGate
	if err := repository.DB.Where("repository_id = ? AND status = ?", 0, "scanning").First(&gate).Error; err == nil {
		gate.Status = gateStatus
		repository.DB.Save(&gate)
	}

	response.Success(c, "webhook received")
}
