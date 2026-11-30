# Prometheus PromQL & Grafana Alerting Triage

## Overview
Effective observability turns raw time-series metrics into actionable SLO alerts without paging on-call engineers for transient spikes. Understanding **Counter** vs. **Gauge** vs. **Histogram** metric types, `rate()` vs. `irate()`, `histogram_quantile()`, and Alertmanager `for:` / `group_by` / `inhibit_rules` is essential for production reliability. In this lab, you will query a live Prometheus instance, fix a broken alerting rule, and extract the flag.

## Learning Objectives
- Distinguish between **Counters** (monotonically increasing, use `rate()`/`increase()`), **Gauges**, and **Histograms** (`_bucket`, `_sum`, `_count`).
- Compute p95/p99 latency from histogram buckets using `histogram_quantile(0.95, sum by (le) (rate(...)))`.
- Diagnose why an alert rule is stuck in `Pending` or failing to fire due to label mismatches or missing `for:` duration.
- Query the Prometheus HTTP API (`/api/v1/query`, `/api/v1/alerts`, `/api/v1/rules`).

## Lab Scenario
A microservice is experiencing elevated `5xx` error rates and p99 latency spikes, but the Prometheus `HighErrorRate` alert never transitioned to `Firing`. Your task is to:
1. Query Prometheus via `curl` or the web UI to measure the true `5xx` error ratio and p99 latency.
2. Inspect `/etc/prometheus/rules.yml` to find the PromQL / label-matcher bug in `HighErrorRate`.
3. Fix the rule, reload Prometheus (`kill -HUP` or `/-/reload`), and retrieve the flag from the alert annotation/endpoint.

## Key Commands & Concepts

### 1. Querying Prometheus via HTTP API
```bash
# Instant query: 5xx error ratio over 5m
curl -sG 'http://127.0.0.1:9090/api/v1/query' \
  --data-urlencode 'query=sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))' | jq .

# Compute p99 latency from histogram buckets
curl -sG 'http://127.0.0.1:9090/api/v1/query' \
  --data-urlencode 'query=histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))' | jq .
```

### 2. Inspecting Rules & Active Alerts
```bash
# Check loaded alerting rules and their health
curl -s http://127.0.0.1:9090/api/v1/rules | jq '.data.groups[].rules[] | {name, state, health, lastError}'

# Validate rule syntax before reloading
promtool check rules /etc/prometheus/rules.yml
```

### 3. Counter Reset Safety
Always wrap **Counters** in `rate()` or `increase()` before aggregating with `sum()`. Never compute `sum(http_requests_total)` and then take `rate()`, as container restarts reset counters and break outer `rate()` calculations.

## Verification Checklist
- [ ] Measured the `5xx` error ratio and p99 latency using PromQL.
- [ ] Fixed the broken alerting rule and verified it with `promtool check rules`.
- [ ] Observed the alert firing and submitted the flag.
