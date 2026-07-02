package measure

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// RollupEngagement computes a simple engagement score (opens + 2*clicks) per
// user from notification_events and upserts it into users_attr. Because
// users_attr is a ReplacingMergeTree keyed by user_id with a version column,
// inserting a new row with a fresh version supersedes the old attributes.
func RollupEngagement(ctx context.Context, conn driver.Conn) (int, error) {
	rows, err := conn.Query(ctx, `
		SELECT user_id,
		       countIf(type='opened') + 2*countIf(type='clicked') AS score
		FROM notification_events
		GROUP BY user_id
		HAVING score > 0`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	b, err := conn.PrepareBatch(ctx, "INSERT INTO users_attr (user_id, engagement)")
	if err != nil {
		return 0, err
	}
	n := 0
	for rows.Next() {
		var uid int64
		var score uint64
		if err := rows.Scan(&uid, &score); err != nil {
			return 0, err
		}
		if err := b.Append(uid, float64(score)); err != nil {
			return 0, err
		}
		n++
	}
	if err := b.Send(); err != nil {
		return 0, err
	}
	return n, nil
}
