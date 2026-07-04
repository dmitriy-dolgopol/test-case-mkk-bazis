// Package cache реализует кеширование в Redis списка задач команды с TTL и
// инвалидацией при изменении данных.
package cache

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

type TaskCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewTaskCache(client *redis.Client, ttl time.Duration) *TaskCache {
	return &TaskCache{client: client, ttl: ttl}
}

type cachedTaskList struct {
	Tasks []domain.Task `json:"tasks"`
	Total int64         `json:"total"`
}

func filterKey(f repository.TaskFilter) string {
	assignee := "any"
	if f.AssigneeID != nil {
		assignee = fmt.Sprintf("%d", *f.AssigneeID)
	}

	raw := fmt.Sprintf("status=%s;assignee=%s;page=%d;size=%d", f.Status, assignee, f.Page, f.PageSize)
	sum := sha1.Sum([]byte(raw))

	return fmt.Sprintf("tasks:team:%d:%s", f.TeamID, hex.EncodeToString(sum[:]))
}

// GetList возвращает закешированный список задач. Третье возвращаемое
// значение — признак наличия записи в кеше (cache hit).
func (c *TaskCache) GetList(ctx context.Context, f repository.TaskFilter) ([]domain.Task, int64, bool) {
	if c.client == nil {
		return nil, 0, false
	}

	raw, err := c.client.Get(ctx, filterKey(f)).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("task cache get error: %v", err)
		}
		return nil, 0, false
	}

	var cached cachedTaskList
	if err := json.Unmarshal(raw, &cached); err != nil {
		log.Printf("task cache unmarshal error: %v", err)
		return nil, 0, false
	}

	return cached.Tasks, cached.Total, true
}

// SetList сохраняет список задач в кеш с настроенным TTL.
func (c *TaskCache) SetList(ctx context.Context, f repository.TaskFilter, tasks []domain.Task, total int64) {
	if c.client == nil {
		return
	}

	payload, err := json.Marshal(cachedTaskList{Tasks: tasks, Total: total})
	if err != nil {
		log.Printf("task cache marshal error: %v", err)
		return
	}

	if err := c.client.Set(ctx, filterKey(f), payload, c.ttl).Err(); err != nil {
		log.Printf("task cache set error: %v", err)
	}
}

// InvalidateTeam удаляет все закешированные списки задач команды teamID.
func (c *TaskCache) InvalidateTeam(ctx context.Context, teamID int64) {
	if c.client == nil {
		return
	}

	pattern := fmt.Sprintf("tasks:team:%d:*", teamID)

	iter := c.client.Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		log.Printf("task cache scan error: %v", err)
		return
	}

	if len(keys) == 0 {
		return
	}

	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		log.Printf("task cache invalidate error: %v", err)
	}
}
