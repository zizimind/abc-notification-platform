package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ErrNoSubscription means the user has no registered Web Push subscription.
var ErrNoSubscription = errors.New("store: no push subscription for user")

// UpsertPushSubscription registers a Web Push subscription for a user,
// idempotent by (user_id, token) via the devices_push_uniq partial index.
func (s *Store) UpsertPushSubscription(ctx context.Context, userID int64, subscription string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO devices (user_id, channel, token, platform)
		 VALUES ($1, 'push', $2, 'web')
		 ON CONFLICT DO NOTHING`,
		userID, subscription)
	return err
}

// GetPushSubscription returns the user's most recent Web Push subscription JSON,
// or ErrNoSubscription if they haven't registered one.
func (s *Store) GetPushSubscription(ctx context.Context, userID int64) (string, error) {
	var sub string
	err := s.pool.QueryRow(ctx,
		`SELECT token FROM devices WHERE user_id=$1 AND channel='push' ORDER BY id DESC LIMIT 1`,
		userID).Scan(&sub)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoSubscription
	}
	return sub, err
}
