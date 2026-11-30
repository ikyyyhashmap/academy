# Cloud & SRE Production Incident Exam

**Duration:** 90 minutes  
**Total Points:** 100

## Exam Overview

This practical assessment simulates high-pressure production incidents across Linux host services, reliability math, and container orchestration.

## Tasks

1. **`systemd-service-recovery` (35 pts):** Diagnose a failing `systemd` unit using `journalctl` and unit file inspection, restore healthy startup, and verify persistence.
2. **`slo-error-budget-burn` (35 pts):** Compute multi-window error budget burn rates from telemetry data and determine whether alerting thresholds are breached.
3. **`kubernetes-pod-troubleshooting` (30 pts):** Investigate `CrashLoopBackOff`, `ImagePullBackOff`, or misconfigured probes/resources in the cluster namespace and restore pod readiness.

## Rules & Submission

- Verify every fix with `systemctl status` / `kubectl get pods` or the unit's grader before moving on.
- Your catalog `commit_sha` is pinned when you start the attempt.
