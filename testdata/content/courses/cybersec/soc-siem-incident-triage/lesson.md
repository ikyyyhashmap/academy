# SOC & SIEM Incident Triage

## Overview
In a Security Operations Center (SOC), raw telemetry arrives from web proxies, authentication services, and host audit logs. Effective triage means rapidly correlating timestamps, source IPs, user agents, and process trees to separate benign noise from an active intrusion—and reconstructing the attacker's timeline.

## Learning Objectives
- Parse and filter structured JSON/NDJSON security logs using `jq`, `awk`, and `grep`.
- Correlate authentication failures, successful logins, and post-exploitation command execution across multiple log sources.
- Identify indicators of compromise (IOCs): anomalous user agents, lateral movement, and data staging.
- Produce a concise incident timeline with root cause and affected accounts.

## Lab Scenario
An alert fired for suspicious outbound traffic from `app-prod-02`. You are given a triage bundle under `/var/log/triage/` containing:
- `auth.log` (SSH/sudo events)
- `nginx_access.json` (NDJSON HTTP access logs)
- `audit_exec.json` (process execution telemetry)

Your task is to trace the initial access vector, identify the compromised account, determine what persistence or exfiltration occurred, and recover the flag from the attacker's staging artifact.

## Key Commands & Concepts

### 1. Filtering NDJSON Logs with `jq`
```bash
# Top source IPs hitting 401/403/500 endpoints
jq -r 'select(.status >= 400) | .remote_addr' /var/log/triage/nginx_access.json \
  | sort | uniq -c | sort -rn | head -n 15

# Inspect requests from a suspicious IP
jq -c 'select(.remote_addr == "203.0.113.45") | {ts: .time, method, uri, status, ua: .user_agent}' \
  /var/log/triage/nginx_access.json
```

### 2. Correlating Authentication & Process Execution
```bash
# Successful SSH logins outside normal patterns
grep -E 'Accepted (publickey|password)' /var/log/triage/auth.log

# Sudo escalations
grep 'sudo:' /var/log/triage/auth.log | grep -v 'pam_unix'

# Process executions by web or non-interactive users
jq -c 'select(.uid == 33 or .ppid_comm == "sshd") | {ts, user, comm, cmdline}' \
  /var/log/triage/audit_exec.json
```

### 3. Timeline Reconstruction
Always anchor events in **UTC** and verify:
1. **Initial Access**: First anomalous HTTP request or brute-force success.
2. **Execution**: Shell or script spawned shortly after initial access.
3. **Persistence / Exfiltration**: Cron jobs, SSH `authorized_keys` edits, or archive creation (`/tmp/*.tar.gz`).

## Verification Checklist
- [ ] Identified the attacker's source IP and initial access endpoint.
- [ ] Correlated the timestamp of initial access with `audit_exec.json` process spawns.
- [ ] Located the staging artifact and extracted the verification flag.
