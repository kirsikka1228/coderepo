package api

import (
	"log"
	"net/http"

	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

// SonarQubeWebhookPayload represents the webhook callback from SonarQube
type SonarQubeWebhookPayload struct {
	ServerURL   string                 `json:"serverUrl"`
	TaskID      string                 `json:"taskId"`
	Status      string                 `json:"status"`
	Branch      map[string]interface{} `json:"branch"`
	QualityGate map[string]interface{} `json:"qualityGate"`
	Properties  map[string]interface{} `json:"properties"`
}

// SonarQubeCallbackHandler receives SonarQube scan-complete webhooks
func SonarQubeCallbackHandler(c *gin.Context) {
	var payload SonarQubeWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid webhook payload")
		return
	}

	gateStatus := "pass"
	if qg, ok := payload.QualityGate["status"].(string); ok && qg != "OK" {
		gateStatus = "fail"
	}

	result := repository.DB.Model(&model.MergeRequest{}).
		Where("quality_gate_status = ?", "scanning").
		Update("quality_gate_status", gateStatus)

	log.Printf("[sonarqube:callback] updated %d MRs to %s", result.RowsAffected, gateStatus)
	response.Success(c, "webhook received")
}
