package task

import (
	"encoding/json"
	"fmt"

	"gitua/internal/config"

	"github.com/hibiken/asynq"
)

// Client wraps the Asynq client for enqueuing tasks
type Client struct {
	client *asynq.Client
}

// NewClient creates an Asynq client connected to Redis
func NewClient() *Client {
	redisCfg := config.GlobalConfig.Redis
	addr := fmt.Sprintf("%s:%d", redisCfg.Host, redisCfg.Port)
	c := asynq.NewClient(asynq.RedisClientOpt{Addr: addr, Password: redisCfg.Password, DB: redisCfg.DB})
	return &Client{client: c}
}

// Enqueue enqueues a task of the given type with the provided payload
func (c *Client) Enqueue(taskType string, payload interface{}, opts ...asynq.Option) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	task := asynq.NewTask(taskType, data, opts...)
	_, err = c.client.Enqueue(task)
	return err
}

// Close shuts down the client connection
func (c *Client) Close() error {
	return c.client.Close()
}
