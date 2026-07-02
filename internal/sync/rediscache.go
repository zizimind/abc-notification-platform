package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/events"
)

type Cache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewCache(rdb *redis.Client, ttl time.Duration) *Cache { return &Cache{rdb: rdb, ttl: ttl} }

func (c *Cache) Write(ctx context.Context, e events.UserEvent) error {
	prefs, _ := json.Marshal(map[string]any{"products": e.Products, "frequency_cap": e.FrequencyCap})
	tokens, _ := json.Marshal(e.DeviceTokens)
	pipe := c.rdb.Pipeline()
	pipe.Set(ctx, fmt.Sprintf("user:%d:prefs", e.UserID), prefs, c.ttl)
	pipe.Set(ctx, fmt.Sprintf("user:%d:tokens", e.UserID), tokens, c.ttl)
	_, err := pipe.Exec(ctx)
	return err
}
