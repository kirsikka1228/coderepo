package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_Success(t *testing.T) {
	cfg := LoadConfig("../../configs/config.yaml")
	assert.NotNil(t, cfg)
	assert.NotZero(t, cfg.Server.Port)
	assert.NotEmpty(t, cfg.Database.Host)
}

func TestLoadConfig_EnvOverride(t *testing.T) {
	os.Setenv("SERVER_PORT", "9999")
	cfg := LoadConfig("../../configs/config.yaml")
	assert.Equal(t, 9999, cfg.Server.Port)
	os.Unsetenv("SERVER_PORT")
}
