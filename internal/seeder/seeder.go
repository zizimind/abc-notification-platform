package seeder

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/zeeshan/abc-notify/internal/events"
)

func GenerateUser(i int64, countries, products []string) events.UserEvent {
	country := countries[i%int64(len(countries))]
	// subscribe to a deterministic non-empty subset
	var subs []string
	for j, p := range products {
		if (i+int64(j))%2 == 0 {
			subs = append(subs, p)
		}
	}
	if len(subs) == 0 {
		subs = []string{products[0]}
	}
	return events.UserEvent{
		Type: events.EventUserCreated, UserID: i, Country: country,
		AppVersion: []string{"4.0", "4.2", "4.3"}[i%3], Products: subs,
		FrequencyCap: 5, DeviceTokens: []string{},
	}
}

type Options struct {
	Count         int64
	Countries     []string
	Products      []string
	ClickHouseDSN string
}

// Run bulk-loads ClickHouse directly (Postgres bulk-load analogous via COPY; omitted for brevity
// in the demo path — ClickHouse is the store the resolver scans). Batches of 100k.
func Run(ctx context.Context, opts Options) error {
	chOpts, err := clickhouse.ParseDSN(opts.ClickHouseDSN)
	if err != nil {
		return err
	}
	conn, err := clickhouse.Open(chOpts)
	if err != nil {
		return err
	}
	const batchN = 100000
	for start := int64(0); start < opts.Count; start += batchN {
		b, err := conn.PrepareBatch(ctx, "INSERT INTO users_attr (user_id, country, app_version, products)")
		if err != nil {
			return err
		}
		end := start + batchN
		if end > opts.Count {
			end = opts.Count
		}
		for i := start; i < end; i++ {
			u := GenerateUser(i, opts.Countries, opts.Products)
			if err := b.Append(u.UserID, u.Country, u.AppVersion, u.Products); err != nil {
				return err
			}
		}
		if err := b.Send(); err != nil {
			return err
		}
	}
	return nil
}
