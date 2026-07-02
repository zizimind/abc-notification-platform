package measure

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/messages"
)

var stageRank = map[string]int{
	messages.EventFailed: 0, messages.EventSent: 1, messages.EventDelivered: 2,
	messages.EventOpened: 3, messages.EventClicked: 4,
}

// monotonic set: only overwrite if the new stage ranks strictly higher, then (re)set TTL.
var monoScript = redis.NewScript(`
local cur = redis.call('GET', KEYS[1])
local curRank = 0
if cur then curRank = tonumber(ARGV[3]) end
if cur == false then curRank = -1 end
if tonumber(ARGV[2]) > curRank then
  redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[4])
  return 1
end
return 0
`)

type Status struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewStatus(rdb *redis.Client, ttl time.Duration) *Status { return &Status{rdb: rdb, ttl: ttl} }

func (s *Status) Record(ctx context.Context, e messages.NotificationEvent) error {
	newRank := stageRank[e.Type]
	key := "notif:status:" + e.NID
	// Read current stage to compute its rank (kept simple; the Lua guards the write atomically).
	cur, err := s.rdb.Get(ctx, key).Result()
	curRank := -1
	if err == nil {
		curRank = stageRank[cur]
	}
	return monoScript.Run(ctx, s.rdb, []string{key},
		e.Type, strconv.Itoa(newRank), strconv.Itoa(curRank), int(s.ttl.Seconds())).Err()
}
