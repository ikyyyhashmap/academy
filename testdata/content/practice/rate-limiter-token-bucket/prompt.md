# Token Bucket Rate Limiter

Implement a Token Bucket rate limiter that processes incoming requests sequentially.

## Input Format
- Line 1: `capacity refill_rate` (two integers: max tokens in bucket, tokens added per second). Initially the bucket is full (`tokens = capacity`).
- Line 2: `N` (number of requests).
- Next `N` lines: `timestamp req_tokens` (non-decreasing integer timestamp in seconds, integer tokens requested).

## Rules
For each request at `(t, req)`:
1. Refill the bucket: `tokens = min(capacity, tokens + (t - last_t) * refill_rate)`.
2. Update `last_t = t` (initially `last_t = 0`).
3. If `tokens >= req`, subtract `req` from `tokens` and print `ALLOW`.
4. Otherwise, leave `tokens` unchanged and print `DENY`.

## Output Format
Print `N` lines, each `ALLOW` or `DENY`.
