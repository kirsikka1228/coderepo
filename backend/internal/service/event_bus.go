package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitua/internal/model"
	"gitua/internal/repository"
)

// EventPayload 定义发送给外部 Webhook 的标准协议体
type EventPayload struct {
	Event     string      `json:"event"`     // 事件类型: push / merge_request / release
	RepoID    uint        `json:"repo_id"`   // 关联仓库
	Timestamp int64       `json:"timestamp"` // 发生时间戳
	Data      interface{} `json:"data"`      // 携带的原子业务上下文
}

// EventTask 总线内部投递任务元数据
type EventTask struct {
	RepositoryID uint
	EventName    string
	Data         interface{}
}

// GlobalEventBus 全局事件分发总线单例
var GlobalEventBus *EventBus

type EventBus struct {
	taskChan chan EventTask
	client   *http.Client
}

// InitEventBus 初始化总线并激活守护 Worker
func InitEventBus() {
	GlobalEventBus = &EventBus{
		taskChan: make(chan EventTask, 1024), // 提供 1024 级高并发缓冲区
		client: &http.Client{
			Timeout: 10 * time.Second, // 强制 10s 熔断，防止外部响应卡死后台 Worker
		},
	}
	// 启动常驻后台的并发投递 Worker
	go GlobalEventBus.startWorker()
}

// PushEvent 外部业务层高频调用的非阻塞入队接口
func (b *EventBus) PushEvent(repoID uint, eventName string, data interface{}) {
	select {
	case b.taskChan <- EventTask{RepositoryID: repoID, EventName: eventName, Data: data}:
	default:
		fmt.Printf("⚠️  [EventBus] 警告：总线队列爆满，丢弃事件 %s (Repo: %d)\n", eventName, repoID)
	}
}

func (b *EventBus) startWorker() {
	fmt.Println("🚀 Webhook 异步事件分发总线 Worker 已全线激活！")
	for task := range b.taskChan {
		ctx := context.Background()
		var hooks []model.Webhook
		// 动态拉取当前仓库订阅了该事件的激活状态 Webhook
		err := repository.DB.WithContext(ctx).
			Where("repository_id = ? AND is_active = ? AND events LIKE ?", task.RepositoryID, true, "%"+task.EventName+"%").
			Find(&hooks).Error
		if err != nil || len(hooks) == 0 {
			continue
		}

		// 序列化 Payload 报文
		payload := EventPayload{
			Event:     task.EventName,
			RepoID:    task.RepositoryID,
			Timestamp: time.Now().Unix(),
			Data:      task.Data,
		}
		jsonBytes, _ := json.Marshal(payload)

		// 循环非阻塞并发触发 HTTP POST
		for _, hook := range hooks {
			go b.deliverWebhook(hook, jsonBytes, task.EventName)
		}
	}
}

func (b *EventBus) deliverWebhook(hook model.Webhook, payloadBytes []byte, eventName string) {
	req, err := http.NewRequest("POST", hook.URL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gitua-Event", eventName)

	// ✨ 安全保障：若配置了 Secret 密钥，则进行标准的 HMAC-SHA256 加签生成数字签名
	if hook.Secret != "" {
		mac := hmac.New(sha256.New, []byte(hook.Secret))
		mac.Write(payloadBytes)
		signature := hex.EncodeToString(mac.Sum(nil))
		req.Header.Set("X-Gitua-Signature", signature)
	}

	resp, err := b.client.Do(req)
	if err != nil {
		fmt.Printf("❌ [Webhook] 异步投递失败 Target: %s, Error: %v\n", hook.URL, err)
		return
	}
	defer resp.Body.Close()

	// 在此处可进一步扩展投递日志库，记录 resp.StatusCode 供审计
}
