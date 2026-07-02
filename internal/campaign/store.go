// Package campaign persists campaign rows and their lifecycle status.
package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zeeshan/abc-notify/internal/messages"
)

const (
	StatusPending   = "pending"
	StatusResolving = "resolving"
	StatusResolved  = "resolved"
	StatusFailed    = "failed"
)

type Store struct {
	pool *pgxpool.Pool
}

type CreateInput struct {
	Product     string
	Title       string
	SegmentJSON json.RawMessage
	Channels    []string
	Priority    messages.Priority
}

type Campaign struct {
	ID          int64
	Product     string
	Title       string
	SegmentJSON json.RawMessage
	Channels    []string
	Priority    messages.Priority
	Status      string
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("campaign: connect: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Create(ctx context.Context, in CreateInput) (int64, error) {
	priority := in.Priority
	if priority == "" {
		priority = messages.PriorityNormal
	}
	var id int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO campaigns (product, title, segment_json, channels, priority)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		in.Product, in.Title, []byte(in.SegmentJSON), in.Channels, string(priority)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("campaign: create: %w", err)
	}
	return id, nil
}

func (s *Store) SetStatus(ctx context.Context, id int64, status string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE campaigns SET status=$2 WHERE id=$1`, id, status)
	if err != nil {
		return fmt.Errorf("campaign: set status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("campaign: id %d not found", id)
	}
	return nil
}

func (s *Store) Get(ctx context.Context, id int64) (Campaign, error) {
	var c Campaign
	var priority string
	err := s.pool.QueryRow(ctx,
		`SELECT id, product, title, segment_json, channels, priority, status
		 FROM campaigns WHERE id=$1`, id).
		Scan(&c.ID, &c.Product, &c.Title, &c.SegmentJSON, &c.Channels, &priority, &c.Status)
	if err != nil {
		return Campaign{}, fmt.Errorf("campaign: get %d: %w", id, err)
	}
	c.Priority = messages.Priority(priority)
	return c, nil
}

// FindByProduct returns the id of the first campaign for a product, if any. Used
// by the Welcome Trigger to locate its idempotent template campaign at startup.
func (s *Store) FindByProduct(ctx context.Context, product string) (int64, bool, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`SELECT id FROM campaigns WHERE product=$1 ORDER BY id LIMIT 1`, product).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("campaign: find by product: %w", err)
	}
	return id, true, nil
}
