// Package resolver turns a campaign's segment into a streaming ClickHouse scan
// and emits resolved user IDs in bounded batches. It never materializes the full
// audience in memory, so a 50M-row segment is safe.
package resolver

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/zeeshan/abc-notify/internal/campaign"
	"github.com/zeeshan/abc-notify/internal/messages"
	"github.com/zeeshan/abc-notify/internal/segment"
)

// BatchSink receives resolved batches. The resolver depends on this narrow
// interface, not on Kafka, so it is trivially testable.
type BatchSink interface {
	Send(ctx context.Context, batch messages.NotificationBatch) error
}

// Resolve streams matching user IDs for a campaign and forwards them in batches
// of at most messages.MaxBatchIDs. A flush after the loop emits the remainder.
func Resolve(ctx context.Context, c campaign.Campaign, conn driver.Conn, sink BatchSink) error {
	where, args, err := segment.Compile(c.SegmentJSON, segment.DefaultRegistry())
	if err != nil {
		return fmt.Errorf("resolver: compile campaign %d: %w", c.ID, err)
	}
	query := "SELECT user_id FROM users_attr WHERE " + where

	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("resolver: query campaign %d: %w", c.ID, err)
	}
	defer rows.Close()

	batch := make([]int64, 0, messages.MaxBatchIDs)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		out := make([]int64, len(batch))
		copy(out, batch)
		batch = batch[:0]
		return sink.Send(ctx, messages.NotificationBatch{CampaignID: c.ID, UserIDs: out})
	}

	for rows.Next() {
		if err := ctx.Err(); err != nil { // honor cancellation mid-scan
			return err
		}
		var id int64
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("resolver: scan campaign %d: %w", c.ID, err)
		}
		batch = append(batch, id)
		if len(batch) == messages.MaxBatchIDs {
			if err := flush(); err != nil {
				return fmt.Errorf("resolver: send batch campaign %d: %w", c.ID, err)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("resolver: rows campaign %d: %w", c.ID, err)
	}
	if err := flush(); err != nil {
		return fmt.Errorf("resolver: final flush campaign %d: %w", c.ID, err)
	}
	return nil
}
