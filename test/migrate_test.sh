#!/usr/bin/env bash
set -euo pipefail
PSQL="docker compose exec -T postgres psql -U abc -d notify -tAc"
$PSQL "SELECT to_regclass('public.outbox') IS NOT NULL AND to_regclass('public.users') IS NOT NULL;"
