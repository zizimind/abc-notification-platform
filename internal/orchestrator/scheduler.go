package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// DeferredItem is a notification held until the user's quiet hours end.
type DeferredItem struct {
	CampaignID int64    `json:"c"`
	UserID     int64    `json:"u"`
	Channels   []string `json:"ch"`
}

// Scheduler holds deferred items in bucket-sharded Redis sorted sets keyed by
// wake time. Bucketing (user_id % N) spreads deferral traffic across cluster
// slots so no single key becomes hot during a large broadcast.
type Scheduler struct {
	rdb     *redis.Client
	buckets int
}

func NewScheduler(rdb *redis.Client, buckets int) *Scheduler {
	if buckets < 1 {
		buckets = 1
	}
	return &Scheduler{rdb: rdb, buckets: buckets}
}

func (s *Scheduler) key(bucket int) string {
	return fmt.Sprintf("schedule:pending:%d", bucket)
}

func (s *Scheduler) bucketFor(userID int64) int {
	b := userID % int64(s.buckets)
	if b < 0 {
		b += int64(s.buckets)
	}
	return int(b)
}

// Defer adds an item to its bucket with the wake time as score.
func (s *Scheduler) Defer(ctx context.Context, item DeferredItem, wakeUnix int64) error {
	raw, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("scheduler: marshal: %w", err)
	}
	if err := s.rdb.ZAdd(ctx, s.key(s.bucketFor(item.UserID)),
		redis.Z{Score: float64(wakeUnix), Member: raw}).Err(); err != nil {
		return fmt.Errorf("scheduler: zadd: %w", err)
	}
	return nil
}

// claimScript atomically returns and removes all members with score <= now.
// Doing range+remove in one script guarantees an item is claimed by exactly one
// caller even with concurrent orchestrator instances.
var claimScript = redis.NewScript(`
local due = redis.call("ZRANGEBYSCORE", KEYS[1], "-inf", ARGV[1])
if #due > 0 then
  redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", ARGV[1])
end
return due
`)

// DrainDue claims all due items across every bucket.
func (s *Scheduler) DrainDue(ctx context.Context, now int64) ([]DeferredItem, error) {
	var items []DeferredItem
	for b := 0; b < s.buckets; b++ {
		res, err := claimScript.Run(ctx, s.rdb, []string{s.key(b)}, now).StringSlice()
		if err != nil {
			return nil, fmt.Errorf("scheduler: drain bucket %d: %w", b, err)
		}
		for _, raw := range res {
			var it DeferredItem
			if err := json.Unmarshal([]byte(raw), &it); err != nil {
				return nil, fmt.Errorf("scheduler: unmarshal: %w", err)
			}
			items = append(items, it)
		}
	}
	return items, nil
}

// clearBucket is a test helper to reset a bucket.
func (s *Scheduler) clearBucket(ctx context.Context, bucket int) { s.rdb.Del(ctx, s.key(bucket)) }
