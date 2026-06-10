package repository

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveDiskPath(t *testing.T) {
	r := &RepoPathResolver{BasePath: "/repos"}
	got := r.ResolveDiskPath(42, "myapp")
	assert.Equal(t, filepath.Join("repos", "owner_42", "myapp.git"), got)
}

func TestResolveDiskPath_DefaultBasePath(t *testing.T) {
	r := &RepoPathResolver{BasePath: "./data/repos"}
	got := r.ResolveDiskPath(1, "test")
	assert.Equal(t, filepath.Join("data", "repos", "owner_1", "test.git"), got)
}
