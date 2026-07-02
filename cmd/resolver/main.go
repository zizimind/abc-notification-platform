package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/segmentio/kafka-go"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/config"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/obs"
	"github.com/zeeshan/abc-notify/internal/resolver"
	"github.com/zeeshan/abc-notify/internal/runtimex"
)

// kafkaSink adapts a kafka.Writer to resolver.BatchSink.
type kafkaSink struct{ w *kafka.Writer }

func (k kafkaSink) Send(ctx context.Context, b messages.NotificationBatch) error {
	if err := b.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return k.w.WriteMessages(ctx, kafka.Message{Key: itob(b.CampaignID), Value: raw})
}

func itob(i int64) []byte   { return []byte(json.Number(fmtInt(i))) }
func fmtInt(i int64) string { b, _ := json.Marshal(i); return string(b) }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, _ := config.Load()
	runtimex.StartDebug(cfg.DebugAddr)
	shutdown, err := obs.Init(ctx, "resolver", cfg.OTelEndpoint)
	if err == nil {
		defer shutdown(context.Background())
	}
	store, err := campaign.New(ctx, cfg.PostgresDSN)
	if err != nil {
		obs.Logger().Error("resolver: store init", "err", err)
		os.Exit(1)
	}
	chOpts, _ := clickhouse.ParseDSN(cfg.ClickHouseDSN)
	conn, err := clickhouse.Open(chOpts)
	if err != nil {
		obs.Logger().Error("resolver: clickhouse init", "err", err)
		os.Exit(1)
	}
	sink := kafkaSink{w: &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers...), Topic: "notifications", AllowAutoTopicCreation: true}}
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: cfg.KafkaBrokers, Topic: "campaign.created", GroupID: "resolver"})
	defer r.Close()

	obs.Logger().Info("resolver started")
	for {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			return // ctx cancelled
		}
		var ev messages.CampaignCreated
		if err := json.Unmarshal(m.Value, &ev); err != nil {
			obs.Logger().Error("resolver: bad campaign.created", "err", err)
			_ = r.CommitMessages(ctx, m)
			continue
		}
		c, err := store.Get(ctx, ev.CampaignID)
		if err != nil {
			obs.Logger().Error("resolver: get campaign", "id", ev.CampaignID, "err", err)
			_ = r.CommitMessages(ctx, m)
			continue
		}
		_ = store.SetStatus(ctx, c.ID, campaign.StatusResolving)
		if err := resolver.Resolve(ctx, c, conn, sink); err != nil {
			obs.Logger().Error("resolver: resolve failed", "id", c.ID, "err", err)
			_ = store.SetStatus(ctx, c.ID, campaign.StatusFailed)
			_ = r.CommitMessages(ctx, m) // do not reprocess a poison segment forever
			continue
		}
		_ = store.SetStatus(ctx, c.ID, campaign.StatusResolved)
		_ = r.CommitMessages(ctx, m) // commit only after full scan streamed
	}
}
