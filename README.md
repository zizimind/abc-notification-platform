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
