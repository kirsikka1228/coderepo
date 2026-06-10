package sonarqube

import (
	"encoding/base64"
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
