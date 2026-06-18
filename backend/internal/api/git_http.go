package api

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"gitua/internal/model"
	"gitua/internal/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// GitHTTPHandler 处理 Git Smart HTTP 协议（git clone / fetch / push 的 HTTP 传输）
type GitHTTPHandler struct {
	DB           *gorm.DB
	PathResolver *repository.RepoPathResolver
}

func NewGitHTTPHandler(db *gorm.DB, pr *repository.RepoPathResolver) *GitHTTPHandler {
	return &GitHTTPHandler{DB: db, PathResolver: pr}
}

// resolveRepo 通过 owner 昵称和仓库名查找仓库
func (h *GitHTTPHandler) resolveRepo(ownerNickname, repoName string) (*model.Repository, error) {
	var user model.User
	if err := h.DB.Where("nickname = ?", ownerNickname).First(&user).Error; err != nil {
		return nil, fmt.Errorf("owner not found: %w", err)
	}
	var repo model.Repository
	if err := h.DB.Where("owner_id = ? AND name = ?", user.ID, repoName).First(&repo).Error; err != nil {
		return nil, fmt.Errorf("repo not found: %w", err)
	}
	return &repo, nil
}

// authenticateGitRequest 对 push 操作做 HTTP Basic Auth
func (h *GitHTTPHandler) authenticateGitRequest(c *gin.Context) bool {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return false
	}

	if strings.HasPrefix(auth, "Basic ") {
		payload, err := base64.StdEncoding.DecodeString(auth[6:])
		if err != nil {
			return false
		}
		pair := strings.SplitN(string(payload), ":", 2)
		if len(pair) != 2 {
			return false
		}
		loginName, password := pair[0], pair[1]

		var user model.User
		if err := h.DB.Where("email = ? OR nickname = ?", loginName, loginName).First(&user).Error; err != nil {
			return false
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			return false
		}

		c.Set("current_user_id", user.ID)
		return true
	}

	return false
}

// pktLine 按 Git pkt-line 格式写入一行（4 位十六进制长度 + 数据）
func pktLine(s string) []byte {
	return []byte(fmt.Sprintf("%04x%s", len(s)+4, s))
}

// GetInfoRefs 处理 GET /{owner}/{repo}.git/info/refs?service=xxx
func (h *GitHTTPHandler) GetInfoRefs(c *gin.Context) {
	service := c.Query("service")
	if service != "git-upload-pack" && service != "git-receive-pack" {
		c.Status(http.StatusForbidden)
		return
	}

	repo, err := h.resolveRepo(c.Param("owner"), strings.TrimSuffix(c.Param("repo"), ".git"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	// push 操作必须认证
	if service == "git-receive-pack" {
		if !h.authenticateGitRequest(c) {
			c.Header("WWW-Authenticate", "Basic realm=\"gitua\"")
			c.Status(http.StatusUnauthorized)
			return
		}
	}

	dir := h.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	// 确认仓库目录存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		log.Printf("[git-http] repo dir not found: %s", dir)
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Content-Type", "application/x-"+service+"-advertisement")
	c.Header("Cache-Control", "no-cache")
	c.Status(http.StatusOK)

	// Git Smart HTTP 协议：先发 service 宣告，再发 flush-pkt，然后管道输出 ref 列表
	c.Writer.Write(pktLine("# service=" + service + "\n"))
	c.Writer.Write([]byte("0000"))
	c.Writer.Flush()

	cmd := exec.Command("git", strings.TrimPrefix(service, "git-"), "--stateless-rpc", "--advertise-refs", ".")
	cmd.Dir = dir
	cmd.Stdout = c.Writer
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Run(); err != nil {
		log.Printf("[git-http] %s advertise error: %v, stderr: %s", service, err, stderrBuf.String())
	}
}

// PostUploadPack 处理 POST /{owner}/{repo}.git/git-upload-pack（fetch / clone）
func (h *GitHTTPHandler) PostUploadPack(c *gin.Context) {
	repo, err := h.resolveRepo(c.Param("owner"), strings.TrimSuffix(c.Param("repo"), ".git"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	dir := h.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	// 确认仓库目录存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		log.Printf("[git-http] repo dir not found: %s", dir)
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Content-Type", "application/x-git-upload-pack-result")
	c.Header("Cache-Control", "no-cache")
	c.Status(http.StatusOK)

	cmd := exec.Command("git", "upload-pack", "--stateless-rpc", ".")
	cmd.Dir = dir
	cmd.Stdin = c.Request.Body
	cmd.Stdout = c.Writer
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Run(); err != nil {
		log.Printf("[git-http] upload-pack error: %v, stderr: %s", err, stderrBuf.String())
	}
}

// PostReceivePack 处理 POST /{owner}/{repo}.git/git-receive-pack（push）
func (h *GitHTTPHandler) PostReceivePack(c *gin.Context) {
	repo, err := h.resolveRepo(c.Param("owner"), strings.TrimSuffix(c.Param("repo"), ".git"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	if !h.authenticateGitRequest(c) {
		c.Header("WWW-Authenticate", "Basic realm=\"gitua\"")
		c.Status(http.StatusUnauthorized)
		return
	}

	dir := h.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	// 确认仓库目录存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		log.Printf("[git-http] repo dir not found: %s", dir)
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Content-Type", "application/x-git-receive-pack-result")
	c.Header("Cache-Control", "no-cache")
	c.Status(http.StatusOK)

	cfgCmd := exec.Command("git", "config", "receive.denyCurrentBranch", "ignore")
	cfgCmd.Dir = dir
	cfgCmd.Run()

	cmd := exec.Command("git", "receive-pack", "--stateless-rpc", ".")
	cmd.Dir = dir
	cmd.Stdin = c.Request.Body
	cmd.Stdout = c.Writer
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Run(); err != nil {
		log.Printf("[git-http] receive-pack error: %v, stderr: %s", err, stderrBuf.String())
	}
}
