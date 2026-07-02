//go:build integration

package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestUpsertPushSubscriptionIdempotent(t *testing.T) {
	ctx := context.Background()
	st, err := New(ctx, "postgres://abc:abc@localhost:5432/notify?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	email := fmt.Sprintf("push+%d@abc.net.au", time.Now().UnixNano())
	uid, err := st.CreateUser(ctx, CreateUserInput{Email: email, PasswordHash: "x", Country: "AU"})
	if err != nil {
		t.Fatal(err)
	}
	sub := `{"endpoint":"https://example/ep1","keys":{"p256dh":"a","auth":"b"}}`
	if err := st.UpsertPushSubscription(ctx, uid, sub); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertPushSubscription(ctx, uid, sub); err != nil { // second time: no error, no dup
		t.Fatal(err)
	}
	var n int
	st.pool.QueryRow(ctx, "SELECT count(*) FROM devices WHERE user_id=$1 AND channel='push'", uid).Scan(&n)
	if n != 1 {
		t.Fatalf("expected 1 push device after idempotent upsert, got %d", n)
	}
}
