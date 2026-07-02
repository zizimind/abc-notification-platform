package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	orch "github.com/zeeshan/abc-notify/internal/orchestrator"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

type kafkaProducer struct{ w *kafka.Writer }

func (k kafkaProducer) Produce(ctx context.Context, topic string, m messages.ChannelMessage) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return k.w.WriteMessages(ctx, kafka.Message{Topic: topic, Value: raw})
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	if shutdown, err := obs.Init(ctx, "orchestrator", cfg.OTelEndpoint); err == nil {
		defer shutdown(context.Background())
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	store, err := campaign.New(ctx, cfg.PostgresDSN)
	if err != nil {
		obs.Logger().Error("orchestrator: store", "err", err)
		os.Exit(1)
	}
	prod := kafkaProducer{w: &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), AllowAutoTopicCreation: true}}
	dlq := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notifications.dlq"}
	scheduler := orch.NewScheduler(rdb, cfg.SchedulerBuckets)
	deps := orch.ProcessDeps{
		Hydrator: orch.NewRedisHydrator(rdb, store), Producer: prod,
		Scheduler: scheduler, Dedup: orch.NewRedisDedup(rdb, 24*time.Hour),
		Counter:     orch.NewRedisCounter(rdb, 24*time.Hour),
		Concurrency: cfg.OrchestratorConcurrency,
	}

	// Scheduler goroutine: drains due deferrals and fans them out. Stops on ctx.
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				due, err := scheduler.DrainDue(ctx, time.Now().Unix())
				if err != nil {
					obs.Logger().Error("scheduler drain", "err", err)
					continue
				}
				for _, it := range due {
					camp := orch.Campaign{Channels: it.Channels, Priority: messages.PriorityNormal}
					_ = orch.FanOutDeferred(ctx, it, camp, deps) // re-enters at freq-cap gate
				}
			}
		}
	}()

	r := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "notifications", GroupID: "orchestrator"})
	defer r.Close()
	obs.Logger().Info("orchestrator started")
	for {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			return
		}
		var batch messages.NotificationBatch
		if err := json.Unmarshal(m.Value, &batch); err != nil {
			_ = dlq.WriteMessages(ctx, kafka.Message{Value: m.Value})
			_ = r.CommitMessages(ctx, m)
			continue
		}
		c, err := store.Get(ctx, batch.CampaignID)
		if err != nil {
			_ = dlq.WriteMessages(ctx, kafka.Message{Value: m.Value})
			_ = r.CommitMessages(ctx, m)
			continue
		}
		camp := orch.Campaign{Channels: c.Channels, Priority: c.Priority,
			Payload: messages.Payload{Title: c.Title, Product: c.Product, Body: c.Title}}
		_ = orch.Process(ctx, batch, camp, deps)
		_ = r.CommitMessages(ctx, m)
	}
}
