---
slug: cloud-sre-incident-runbook
title: "Systemd Service Recovery Runbook for Production"
kind: guide
author: Academy SRE Team
published_at: 2026-11-30
read_minutes: 5
tags: [sre, systemd, linux, runbook]
linked_unit_slug: systemd-service-recovery
summary: Step-by-step triage runbook for recovering failed systemd units using systemctl, journalctl, and unit-file overrides.
---

# Systemd Service Recovery Runbook for Production

When a critical daemon stops responding in production, a structured triage sequence prevents guesswork and prolonged downtime.

## 1. Check Unit State & Recent Logs

```bash
systemctl status <service> --no-pager
journalctl -u <service> -n 50 --no-pager
```

## 2. Validate Unit Configuration

If the unit file was recently edited, reload the daemon and verify syntax:

```bash
systemd-analyze verify /etc/systemd/system/<service>.service
systemctl daemon-reload
```

## 3. Common Failure Modes

- **Exit code 203/EXEC:** Missing binary, wrong `ExecStart` path, or missing execute permissions.
- **Exit code 1 / Permission denied:** `User=` / `Group=` mismatch on state or socket directories.
- **Restart loop:** Check `RestartSec=` and `StartLimitBurst=` so transient dependency delays don't trip `start-limit-hit`.

Practice this workflow in [Systemd Service Recovery](/workspace/systemd-service-recovery).
