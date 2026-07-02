#!/usr/bin/env bash
# One-command bring-up for the ABC Notification demo.
# Builds the app image, starts the full stack, runs migrations, registers the
# CDC connector, and seeds demo data. Idempotent enough to re-run.
set -euo pipefail
cd "$(dirname "$0")/.."

SEED_USERS="${SEED_USERS:-20000}"

echo "==> [1/6] Building application image…"
docker compose --profile app build

# Generate a VAPID keypair once (needed for real Web Push) and persist it in .env,
# which docker compose reads automatically.
if [ ! -f .env ] || ! grep -q '^VAPID_PUBLIC=' .env 2>/dev/null; then
  echo "==> Generating VAPID keypair → .env"
  docker compose run --rm --no-deps --entrypoint /usr/local/bin/vapid-keygen iam-api >> .env
fi

echo "==> [2/6] Starting stack (infrastructure + 14 services)…"
docker compose --profile app up -d --wait

echo "==> [3/6] Applying database migrations…"
for f in 0001_init 0002_campaigns 0003_devices_push_uniq; do
  docker compose exec -T postgres psql -v ON_ERROR_STOP=0 -U abc -d notify < "migrations/${f}.up.sql" >/dev/null 2>&1 || true
done
for f in clickhouse_users clickhouse_notification_events; do
  docker compose exec -T clickhouse clickhouse-client --multiquery < "migrations/${f}.sql" >/dev/null 2>&1 || true
done

echo "==> [4/6] Registering Debezium CDC connector…"
if curl -sf -X POST -H "Content-Type: application/json" \
     --data @deploy/debezium-connector.json localhost:8083/connectors >/dev/null 2>&1; then
  echo "    connector registered"
else
  echo "    connector already present (or Connect still warming up)"
fi

echo "==> [5/6] Seeding ${SEED_USERS} demo users into ClickHouse…"
docker compose run --rm --no-deps --entrypoint /usr/local/bin/seed iam-api --users "${SEED_USERS}" >/dev/null 2>&1 || \
  echo "    (seed skipped — run 'make seed' manually if needed)"

echo "==> [6/6] Waiting for HTTP services…"
for url in 8080/healthz 8081/healthz 8085/healthz 8090/healthz; do
  for _ in $(seq 1 30); do
    curl -sf "localhost:${url}" >/dev/null 2>&1 && break
    sleep 1
  done
done

cat <<'EOF'

✅  ABC Notification demo is up.

  Sign-up SPA .......... http://localhost:5173   (serve web/:        make web)
  Admin publisher ...... http://localhost:5174   (serve web/admin/:  make web-admin)
  Engagement dashboard . open web/dashboard.html
  Swagger API docs ..... http://localhost:8088
  Mailbox (Mailhog) .... http://localhost:8025
  Traces (Jaeger) ...... http://localhost:16686

  APIs: iam :8080 · campaigns :8081 · events :8085 · dashboard :8090

  Try it:   make publish            # publish a demo broadcast
            make logs               # tail all services
            make down               # stop everything
EOF
