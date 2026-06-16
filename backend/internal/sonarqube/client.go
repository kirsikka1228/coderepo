package sonarqube

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client wraps HTTP calls to a SonarQube server
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewClient creates a SonarQube API client
func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// AuthHeader returns the Basic auth header value for SonarQube API
func (c *Client) AuthHeader() string {
	auth := base64.StdEncoding.EncodeToString([]byte(c.Token + ":"))
	return fmt.Sprintf("Basic %s", auth)
}

// TriggerScanResponse is the SonarQube API response for a scan trigger
type TriggerScanResponse struct {
	Task struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"task"`
}

// TriggerScan sends a scan request to SonarQube via its web API
func (c *Client) TriggerScan(projectKey, branch string) (*TriggerScanResponse, error) {
	url := fmt.Sprintf("%s/api/ce/submit?projectKey=%s&name=%s", c.BaseURL, projectKey, branch)
	req, _ := http.NewRequest("POST", url, nil)
	req.Header.Set("Authorization", c.AuthHeader())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sonarqube scan trigger failed: %w", err)
	}
	defer resp.Body.Close()

	var result TriggerScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

// QualityGateStatusResponse is the SonarQube quality gate status for a project
type QualityGateStatusResponse struct {
	ProjectStatus struct {
		Status string `json:"status"` // OK, ERROR, WARN
	} `json:"projectStatus"`
}

// GetQualityGateStatus queries the current quality gate status for a project
func (c *Client) GetQualityGateStatus(projectKey string) (*QualityGateStatusResponse, error) {
	url := fmt.Sprintf("%s/api/qualitygates/project_status?projectKey=%s", c.BaseURL, projectKey)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", c.AuthHeader())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result QualityGateStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}
// Issue represents a single SonarQube issue
type Issue struct {
	Key       string `json:"key"`
	Rule      string `json:"rule"`
	Severity  string `json:"severity"`
	Component string `json:"component"`
	Message   string `json:"message"`
	Type      string `json:"type"`
}

// IssuesResponse is the SonarQube API response for issue search
type IssuesResponse struct {
	Total  int     `json:"total"`
	Issues []Issue `json:"issues"`
}

// GetIssues fetches code issues (bugs, vulnerabilities, code smells) for a project
func (c *Client) GetIssues(projectKey string) (*IssuesResponse, error) {
	url := fmt.Sprintf("%s/api/issues/search?projectKeys=%s&types=BUG,VULNERABILITY,CODE_SMELL&ps=100", c.BaseURL, projectKey)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", c.AuthHeader())
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sonarqube issues fetch failed: %w", err)
	}
	defer resp.Body.Close()
	var result IssuesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}
