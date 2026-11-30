---
slug: cybersec-sqli-detection-writeup
title: "SQLi Auth Bypass: Exploitation & Detection Writeup"
kind: writeup
author: Academy Security Team
published_at: 2026-11-30
read_minutes: 6
tags: [appsec, sqli, detection, writeup]
linked_unit_slug: web-sqli-auth-bypass
summary: Walkthrough of a classic authentication-bypass SQL injection vulnerability, why string interpolation fails, and how to detect it in access logs.
---

# SQLi Auth Bypass: Exploitation & Detection Writeup

Authentication bypass via SQL injection remains one of the most impactful web vulnerabilities when user input is concatenated directly into SQL queries.

## Vulnerable Pattern

```sql
SELECT id, username FROM users WHERE username = '$user' AND password_hash = '$hash';
```

Supplying `' OR '1'='1' -- ` in the username field short-circuits the `WHERE` clause and comments out the password check.

## Remediation

Always use parameterized queries (prepared statements) so the database driver treats user input strictly as data, never executable SQL syntax.

## Detection in Logs

Watch for:
- URL-encoded quotes (`%27`), comment sequences (`--`, `/*`), and boolean tautologies (`OR 1=1`) in POST bodies or query strings.
- Sudden spikes in HTTP 200 responses on `/login` from single-IP bursts.

Try the lab yourself in [Web SQLi Auth Bypass](/workspace/web-sqli-auth-bypass).
