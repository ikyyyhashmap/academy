# Kubernetes Pod & Networking Troubleshooting

## Overview
When a Kubernetes workload fails in production, symptoms like `CrashLoopBackOff`, `ImagePullBackOff`, `Pending`, or `502 Bad Gateway` from a Service require a systematic diagnostic workflow across Pod events, container logs, readiness/liveness probes, and CoreDNS/Endpoints.

## Learning Objectives
- Triage `Pending`, `ImagePullBackOff`, `CrashLoopBackOff`, and `OOMKilled` states using `kubectl describe` and `kubectl logs --previous`.
- Diagnose Service-to-Pod connectivity failures by inspecting `Endpoints` (`kubectl get endpoints`) and label selectors.
- Debug cluster DNS resolution (`CoreDNS`) and `NetworkPolicy` blocks from an ephemeral debug container.
- Fix broken liveness/readiness probes and resource limits without downtime.

## Lab Scenario
The `payments` namespace has three broken workloads:
1. `api-gateway` is stuck in `CrashLoopBackOff`.
2. `worker-queue` is `Running` but its `Service` returns connection refused.
3. `db-migrator` is `Pending` due to scheduling constraints.

Use `kubectl` to diagnose each failure, repair the manifests or runtime state, and retrieve the flag from the healthy `api-gateway` `/healthz` endpoint.

## Key Commands & Concepts

### 1. Pod State & Crash Triage
```bash
# Overview of all pods and events in the namespace
kubectl -n payments get pods -o wide
kubectl -n payments get events --sort-by='.lastTimestamp' | tail -n 20

# Inspect previous container crash logs and exit code
kubectl -n payments logs <pod> --previous
kubectl -n payments describe pod <pod> | grep -A10 -E 'State:|Last State:|Events:'
```
- **Exit Code 137**: `SIGKILL` (often `OOMKilled` — check `Reason: OOMKilled`).
- **Exit Code 1 / 2**: Application startup error or missing `ConfigMap`/`Secret` key.

### 2. Service & Endpoints Verification
```bash
# Verify the Service selector matches Pod labels and has active endpoints
kubectl -n payments get svc,endpoints
kubectl -n payments get pods --show-labels
```
If `ENDPOINTS` is `<none>`, the Service `selector` does not match any `Ready` Pod's labels (or the readiness probe is failing).

### 3. Ephemeral Network & DNS Debugging
```bash
# Run a temporary debug pod to test DNS and TCP connectivity
kubectl -n payments run netdebug --rm -it --image=busybox:1.36 --restart=Never -- \
  sh -c 'nslookup api-gateway.payments.svc.cluster.local && wget -qO- http://api-gateway:8080/healthz'
```

## Verification Checklist
- [ ] Resolved `Pending` scheduling issue on `db-migrator`.
- [ ] Fixed `CrashLoopBackOff` on `api-gateway` and confirmed `Ready 1/1`.
- [ ] Verified `Endpoints` populated for `worker-queue` Service.
- [ ] Retrieved the flag from the healthy service endpoint.
