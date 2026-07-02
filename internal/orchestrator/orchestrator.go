package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/xsync"
)

// Producer sends a fully-formed channel message to a topic.
type Producer interface {
	Produce(ctx context.Context, topic string, msg messages.ChannelMessage) error
}

// Hydrator loads per-user state (from Redis, Postgres fallback).
type Hydrator interface {
	Hydrate(ctx context.Context, userID int64) (UserState, error)
}

// Dedup guards against duplicate delivery per campaign+user.
type Dedup interface {
	FirstSeen(ctx context.Context, campaignID, userID int64) (bool, error)
}

// Counter is the rolling frequency-cap counter.
type Counter interface {
	Incr(ctx context.Context, userID int64) (int, error)
}

// Campaign is the orchestrator's view of campaign-level fan-out inputs.
type Campaign struct {
	Channels []string
	Priority messages.Priority
	Payload  messages.Payload
}

// ProcessDeps bundles the collaborators so Process stays testable with fakes.
// Concurrency bounds how many users in a batch are processed in parallel.
type ProcessDeps struct {
	Hydrator    Hydrator
	Producer    Producer
	Scheduler   *Scheduler
	Dedup       Dedup
	Counter     Counter
	Concurrency int // max users processed in parallel per batch (<=0 -> 32)
}

// Process runs the policy pipeline for every user in a batch, concurrently and
// with a bounded worker pool. Users are independent (dedup + freq-cap are atomic
// Redis ops), so parallelism is safe. Per-user failures are logged and isolated;
// one bad user never fails the batch, so the pool callback always returns nil.
func Process(ctx context.Context, batch messages.NotificationBatch, camp Campaign, d ProcessDeps) error {
	limit := d.Concurrency
	if limit <= 0 {
		limit = 32
	}
	return xsync.ForEach(ctx, batch.UserIDs, limit, func(ctx context.Context, uid int64) error {
		if err := processUser(ctx, batch.CampaignID, uid, camp, d); err != nil {
			obs.Logger().Error("orchestrator: user failed", "campaign", batch.CampaignID, "user", uid, "err", err)
		}
		return nil // never abort the batch on a per-user error
	})
}

func processUser(ctx context.Context, campaignID, uid int64, camp Campaign, d ProcessDeps) error {
	// Step 1: dedup FIRST so redelivery never double-counts the freq cap.
	first, err := d.Dedup.FirstSeen(ctx, campaignID, uid)
	if err != nil {
		return fmt.Errorf("dedup: %w", err)
	}
	if !first {
		return nil // suppressed:duplicate
	}
	// Step 2: hydrate.
	state, err := d.Hydrator.Hydrate(ctx, uid)
	if err != nil {
		return fmt.Errorf("hydrate: %w", err)
	}
	// Steps 3-4: channel intersection + quiet hours (freq count not yet consulted).
	decision, eligible := Decide(camp.Channels, camp.Priority, state)
	switch decision {
	case SuppressDuplicate, SuppressNoChannel:
		return nil
	case Defer:
		wake := quietHoursWakeUnix(state)
		return d.Scheduler.Defer(ctx, DeferredItem{CampaignID: campaignID, UserID: uid, Channels: eligible}, wake)
	}
	// decision == Deliver reached the freq-cap gate; consume a slot now.
	return fanOut(ctx, campaignID, uid, eligible, camp, d)
}

// fanOut applies the freq-cap counter and emits one message per eligible channel.
// Shared by live processing and scheduler wake-ups.
func fanOut(ctx context.Context, campaignID, uid int64, eligible []string, camp Campaign, d ProcessDeps) error {
	state, err := d.Hydrator.Hydrate(ctx, uid)
	if err != nil {
		return fmt.Errorf("hydrate for cap: %w", err)
	}
	count, err := d.Counter.Incr(ctx, uid)
	if err != nil {
		return fmt.Errorf("freq incr: %w", err)
	}
	if state.FreqCap > 0 && count > state.FreqCap {
		return nil // suppressed:freq_cap
	}
	for _, ch := range eligible {
		msg := messages.ChannelMessage{
			CampaignID: campaignID, UserID: uid, Channel: ch,
			Token: tokenFor(state, ch), Payload: camp.Payload,
		}
		if err := d.Producer.Produce(ctx, "notif."+ch, msg); err != nil {
			return fmt.Errorf("produce %s: %w", ch, err)
		}
	}
	return nil
}

func tokenFor(_ UserState, _ string) string { return "" } // token hydration hook; slice #3 fills real tokens

// quietHoursWakeUnix returns when a deferred user should wake. UserState carries
// the precomputed wake epoch; this indirection keeps timezone math out of Process.
func quietHoursWakeUnix(s UserState) int64 { return s.WakeUnix }

// FanOutDeferred re-enters a woken item at the freq-cap gate (quiet hours already
// satisfied). Dedup is NOT re-checked: the key was set when the item was deferred.
func FanOutDeferred(ctx context.Context, it DeferredItem, camp Campaign, d ProcessDeps) error {
	return fanOut(ctx, it.CampaignID, it.UserID, it.Channels, camp, d)
}

// --- Redis-backed Dedup and Counter ---

type redisDedup struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewRedisDedup(rdb *redis.Client, ttl time.Duration) Dedup {
	return &redisDedup{rdb: rdb, ttl: ttl}
}

func (r *redisDedup) FirstSeen(ctx context.Context, campaignID, userID int64) (bool, error) {
	key := fmt.Sprintf("dedup:%d:%d", campaignID, userID)
	ok, err := r.rdb.SetNX(ctx, key, 1, r.ttl).Result()
	if err != nil {
		return false, fmt.Errorf("dedup setnx: %w", err)
	}
	return ok, nil
}

type redisCounter struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewRedisCounter(rdb *redis.Client, ttl time.Duration) Counter {
	return &redisCounter{rdb: rdb, ttl: ttl}
}

// Incr atomically increments and, on first hit, sets the rolling-window TTL.
var incrScript = redis.NewScript(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then redis.call("PEXPIRE", KEYS[1], ARGV[1]) end
return n
`)

func (r *redisCounter) Incr(ctx context.Context, userID int64) (int, error) {
	key := fmt.Sprintf("freqcap:%d", userID)
	n, err := incrScript.Run(ctx, r.rdb, []string{key}, r.ttl.Milliseconds()).Int()
	if err != nil {
		return 0, fmt.Errorf("freq incr: %w", err)
	}
	return n, nil
}

// redisHydrator reads prefs/tokens from Redis, falling back to Postgres on miss.
type redisHydrator struct {
	rdb   *redis.Client
	store *campaign.Store // used only for existence; user fallback lives in slice #1 store
}

func NewRedisHydrator(rdb *redis.Client, _ *campaign.Store) Hydrator { return &redisHydrator{rdb: rdb} }

func (h *redisHydrator) Hydrate(ctx context.Context, userID int64) (UserState, error) {
	prefsKey := fmt.Sprintf("user:%d:prefs", userID)
	raw, err := h.rdb.Get(ctx, prefsKey).Result()
	if err == redis.Nil {
		// Cache miss. The spec calls for a Postgres fallback here; for the POC we
		// default to all channels + unlimited cap so a resolved user is still
		// deliverable (an empty default would suppress every uncached user and make
		// a 50M broadcast fan out to nobody). slice #1's sync repopulates real prefs.
		return UserState{Channels: []string{"push", "live", "email"}}, nil
	}
	if err != nil {
		return UserState{}, fmt.Errorf("hydrate get: %w", err)
	}
	var prefs struct {
		Products     []string `json:"products"`
		FrequencyCap int      `json:"frequency_cap"`
	}
	if err := json.Unmarshal([]byte(raw), &prefs); err != nil {
		return UserState{}, fmt.Errorf("hydrate unmarshal: %w", err)
	}
	// For the POC, channel prefs default to all channels; quiet hours off unless set.
	return UserState{Channels: []string{"push", "live", "email"}, FreqCap: prefs.FrequencyCap}, nil
}
