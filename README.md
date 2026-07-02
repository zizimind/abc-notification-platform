# ABC Notification POC — Slice #1: Identity & Ingest

## Run the stack
```bash
docker compose up -d
docker compose cp migrations/0001_init.up.sql postgres:/tmp/up.sql
docker compose exec -T postgres psql -U abc -d notify -f /tmp/up.sql
docker compose cp migrations/clickhouse_users.sql clickhouse:/tmp/ch.sql
docker compose exec -T clickhouse clickhouse-client --queries-file /tmp/ch.sql
curl -s -X POST -H "Content-Type: application/json" \
  --data @deploy/debezium-connector.json localhost:8083/connectors
```

## Run services
```bash
go run ./cmd/iam-api &
go run ./cmd/sync-worker &
```

## Demo
- Serve `web/` (`cd web && python3 -m http.server 5173`) and sign up at http://localhost:5173
- Verify: `docker compose exec -T clickhouse clickhouse-client -q "SELECT count() FROM users_attr"`

## Seed 50M
```bash
go run ./cmd/seed --users 50000000
```

## Tests
```bash
go test ./...
go test ./test/integration/ -v
k6 run test/k6/smoke.js
k6 run test/k6/stress.js
```

## Traces
Jaeger UI: http://localhost:16686

## Slice #2 — Publish, Resolve & Fan-out

### Run services
```bash
docker compose cp migrations/0002_campaigns.up.sql postgres:/tmp/c.sql
docker compose exec -T postgres psql -U abc -d notify -f /tmp/c.sql
go run ./cmd/push-api &
go run ./cmd/resolver &
go run ./cmd/orchestrator &
```

### Publish
- Admin page: `cd web/admin && python3 -m http.server 5174` → http://localhost:5174
- Bulk: `go run ./cmd/publish-cli --count 100`

### Verify fan-out
```bash
docker compose exec -T kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:29092 \
  --topic notif.push --from-beginning --max-messages 5 --timeout-ms 15000
```

### Auto welcome
```bash
go run ./cmd/welcome &   # each signup → single-user high-priority welcome via the orchestrator
```

### Tests
```bash
go test ./... -race
go test ./test/integration/ -run TestPublishResolvesAndFansOut -v
k6 run test/k6/publish_stress.js
```

## Deliver & Measure (spec #3)

### One-time setup
```bash
go run ./cmd/vapid-keygen            # export VAPID_PRIVATE / VAPID_PUBLIC
docker compose up -d mailhog
docker compose cp migrations/clickhouse_notification_events.sql clickhouse:/tmp/ne.sql
docker compose exec -T clickhouse clickhouse-client --queries-file /tmp/ne.sql
docker compose cp migrations/0003_devices_push_uniq.up.sql postgres:/tmp/3.sql
docker compose exec -T postgres psql -U abc -d notify -f /tmp/3.sql
```

### Run the delivery + measurement plane
```bash
go run ./cmd/events-api &      # :8085  (open/click ingest)
go run ./cmd/events-sink &     #        (notification.events -> ClickHouse + Redis)
go run ./cmd/dashboard-api &   # :8090  (SSE funnel)
go run ./cmd/push-worker &     # real Web Push
go run ./cmd/email-worker &    # -> Mailhog (http://localhost:8025)
go run ./cmd/live-worker &     # :8082  SSE live feed
go run ./cmd/mobile-worker & go run ./cmd/sms-worker &   # simulated
```

### Demo
- Open `web/` (`cd web && python3 -m http.server 5173`), sign up, click **Enable push**, then publish/welcome (spec #2) → a real OS notification appears.
- Watch the funnel: open `web/dashboard.html`, enter the campaign id.
- Email: view messages at http://localhost:8025.

### Tests
```bash
go test ./...
go test ./test/integration/ -run TestDeliverToFunnel -v
k6 run test/k6/events.js
```
