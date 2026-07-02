# Observability & profiling (dev)

The platform ships three layers of runtime visibility. The first is always on; the
profiling/metrics UIs are an **opt-in overlay** so the base `make demo` stays lean.

| Layer | What | Always on? |
|-------|------|-----------|
| **Traces** | OpenTelemetry → Jaeger (`http://localhost:16686`) | yes |
| **Metrics** | Prometheus `/metrics` on every service (`:6060`) | yes (endpoint) |
| **pprof** | heap / CPU / goroutine / block / mutex profiles (`:6060/debug/pprof`) | yes (endpoint) |
| **Dashboards** | cAdvisor + Prometheus + Grafana | overlay (`make observe`) |

## Start the profiling stack

```bash
make observe
```

This brings up the full app stack plus:

| UI | URL | Shows |
|----|-----|-------|
| **Grafana** | http://localhost:3000 | "ABC — Runtime & Containers" dashboard (heap, goroutines, CPU, GC, per-container CPU/mem). Anonymous admin, no login. |
| **Prometheus** | http://localhost:9090 | raw metrics + target health (`Status → Targets`) |
| **cAdvisor** | http://localhost:8089 | live per-container CPU / memory / network |

`make observe-down` stops it.

## pprof — heaps, CPU, goroutines

Every service exposes pprof on its own `:6060`, mapped to a distinct host port:

| Port | Service | Port | Service |
|------|---------|------|---------|
| 6060 | iam-api | 6067 | events-sink |
| 6061 | sync-worker | 6068 | dashboard-api |
| 6062 | push-api | 6069 | push-worker |
| 6063 | resolver | 6070 | email-worker |
| 6064 | orchestrator | 6071 | live-worker |
| 6065 | welcome | 6072 | mobile-worker |
| 6066 | events-api | 6073 | sms-worker |

```bash
# Interactive heap flame graph for the orchestrator (opens a browser):
make heap PPROF_PORT=6064
# 30-second CPU profile:
make cpu  PPROF_PORT=6064
# Goroutine stacks (spot leaks / stuck consumers):
make goroutines PPROF_PORT=6064

# Or drive go tool pprof directly:
go tool pprof http://localhost:6064/debug/pprof/heap
go tool pprof "http://localhost:6070/debug/pprof/profile?seconds=30"   # email-worker CPU
curl "http://localhost:6062/debug/pprof/allocs" -o allocs.pb.gz         # push-api allocations
```

Useful profiles at `:60xx/debug/pprof/`: `heap` (in-use memory), `allocs` (cumulative
allocations), `profile` (CPU), `goroutine`, `block`, `mutex`, `trace` (execution tracer).
Block and mutex sampling are enabled at startup so contention profiles are populated.

## Quick container resource check (no overlay needed)

```bash
docker stats                    # live CPU/mem/net for every container
make logs                       # tail all service logs
```

## Notes

- Profiling is gated by the `DEBUG_ADDR` env var (default `:6060` in the app profile). Unset it
  (or don't expose the port) in production, or keep `:6060` bound to a private network only.
- Go runtime metrics (`go_memstats_*`, `go_goroutines`, `process_cpu_seconds_total`) come free with
  the Prometheus client; the Grafana dashboard is built on them plus cAdvisor's `container_*` series.
