package sonarqube

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewClient_SetsDefaults(t *testing.T) {
	c := NewClient("http://sonar:9000", "token123")
	assert.Equal(t, "http://sonar:9000", c.BaseURL)
	assert.Equal(t, "token123", c.Token)
	assert.NotNil(t, c.HTTPClient)
}

func TestAuthHeader(t *testing.T) {
	c := NewClient("http://sonar:9000", "token123")
	header := c.AuthHeader()
	assert.Contains(t, header, "Basic ")
	assert.NotEqual(t, "Basic ", header)
}
