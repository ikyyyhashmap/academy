# Cybersecurity SOC & AppSec Practical Exam

**Duration:** 90 minutes  
**Total Points:** 100

## Exam Overview

This practical assessment evaluates both offensive/AppSec understanding and defensive SOC triage skills in an isolated lab environment.

## Tasks

1. **`web-sqli-auth-bypass` (35 pts):** Identify and exploit the SQL injection vulnerability in the target login endpoint, then retrieve the per-session dynamic flag.
2. **`log-anomaly-detector` (35 pts):** Write a parser/detector to flag anomalous authentication bursts and suspicious IP patterns from structured access logs.
3. **`soc-siem-incident-triage` (30 pts):** Correlate SIEM alerts, isolate the initial access vector, and document the timeline of compromise.

## Rules & Submission

- All lab traffic is strictly isolated; do not attempt to scan or access external networks.
- Submit dynamic flags in the `ACADEMY{...}` format where required.
- Your catalog `commit_sha` is pinned at exam start.
