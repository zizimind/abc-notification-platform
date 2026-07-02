// Package store is the Postgres source of truth for users. CreateUser writes the
// domain rows and an outbox event in a single transaction (transactional-outbox
// pattern) so there is no dual-write gap between the DB and Kafka/CDC.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zeeshan/abc-notify/internal/events"
)

type Store struct{ pool *pgxpool.Pool }

type CreateUserInput struct {
	Email, PasswordHash, Country, Locale, AppVersion string
	Products                                         []string
	DeviceToken                                      string
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("store: connect: %w", err)
	}
	return &Store{pool: pool}, nil
}

// CreateUser inserts the user, devices, subscriptions, preferences, and one
// outbox row atomically. The transaction is rolled back on any error.
func (s *Store) CreateUser(ctx context.Context, in CreateUserInput) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: begin: %w", err)
	}
	defer tx.Rollback(ctx)

	var id int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO users (email, auth_hash, country, locale, app_version)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		in.Email, in.PasswordHash, in.Country, in.Locale, in.AppVersion).Scan(&id); err != nil {
		return 0, fmt.Errorf("store: insert user: %w", err)
	}
	if in.DeviceToken != "" {
		if _, err := tx.Exec(ctx,
			`INSERT INTO devices (user_id, channel, token, platform) VALUES ($1,'web',$2,'web')`,
			id, in.DeviceToken); err != nil {
			return 0, fmt.Errorf("store: insert device: %w", err)
		}
	}
	for _, p := range in.Products {
		if _, err := tx.Exec(ctx,
			`INSERT INTO subscriptions (user_id, product) VALUES ($1,$2)`, id, p); err != nil {
			return 0, fmt.Errorf("store: insert subscription %q: %w", p, err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO preferences (user_id) VALUES ($1)`, id); err != nil {
		return 0, fmt.Errorf("store: insert preferences: %w", err)
	}

	evt := events.UserEvent{
		Type: events.EventUserCreated, UserID: id, Country: in.Country, Locale: in.Locale,
		AppVersion: in.AppVersion, Products: in.Products, DeviceTokens: []string{in.DeviceToken},
	}
	payload, err := evt.Marshal()
	if err != nil {
		return 0, fmt.Errorf("store: marshal outbox event: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO outbox (aggregate_id, event_type, payload) VALUES ($1,$2,$3)`,
		id, events.EventUserCreated, payload); err != nil {
		return 0, fmt.Errorf("store: insert outbox: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("store: commit: %w", err)
	}
	return id, nil
}
