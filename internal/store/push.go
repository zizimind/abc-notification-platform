package store

import "context"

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
