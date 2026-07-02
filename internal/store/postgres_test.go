//go:build integration

package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestCreateUserWritesOutboxInSameTx(t *testing.T) {
	ctx := context.Background()
	st, err := New(ctx, "postgres://abc:abc@localhost:5432/notify?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	email := fmt.Sprintf("u%d@abc.net.au", time.Now().UnixNano())
	id, err := st.CreateUser(ctx, CreateUserInput{
		Email: email, PasswordHash: "x", Country: "AU", Locale: "en-AU",
		AppVersion: "4.2.0", Products: []string{"iview"}, DeviceToken: "tok1",
	})
	if err != nil {
		t.Fatal(err)
	}
	var outboxCount int
	if err := st.pool.QueryRow(ctx,
		`SELECT count(*) FROM outbox WHERE aggregate_id=$1 AND event_type='user.created'`, id).
		Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 1 {
		t.Fatalf("expected 1 outbox row, got %d", outboxCount)
	}
}
