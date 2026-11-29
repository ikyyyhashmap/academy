# Systemd Service Recovery & Hardening

## Learning Objectives
1. Diagnose failed systemd services using `systemctl status`, `journalctl`, and unit dependency trees.
2. Identify and resolve `MemoryMax` / OOMKill events and misconfigured `Restart=` policies.
3. Apply systemd sandboxing directives to reduce blast radius without breaking service functionality.

---

## Diagnostic Workflow

### 1. Inspect Unit State & Logs
```bash
# Check overall failed units
systemctl --failed

# Inspect unit status, exit code, and cgroup memory
systemctl status academy-worker.service

# View logs for the current boot, most recent first
journalctl -u academy-worker.service -b -n 100 --no-pager

# Check kernel OOM killer events
dmesg -T | grep -i -E "oom|killed process"
```

### 2. Common Failure Modes
- **`status=137` / `OOMKilled`:** The service exceeded its cgroup `MemoryMax=` limit. Either raise `MemoryMax=` appropriately or fix the memory leak.
- **`status=203/EXEC`:** The `ExecStart=` binary path is missing, not executable, or blocked by `NoExecPaths=`.
- **Dependency Deadlock:** `Requires=` or `After=` points to a missing or masked unit.

### 3. Recovery & Hardening Directives
```ini
[Service]
ExecStart=/usr/local/bin/academy-worker
Restart=on-failure
RestartSec=3s
MemoryMax=512M

# Sandboxing
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/var/lib/academy-worker
```

After editing a unit file or drop-in (`/etc/systemd/system/<unit>.d/override.conf`), always reload the daemon:
```bash
systemctl daemon-reload
systemctl restart academy-worker.service
```
