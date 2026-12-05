# Change Request Risk Gate & Rollback Validator

Every infrastructure change goes through a risk review: blast radius, redundancy during the window,
rollback steps, and maintenance-window rules. The review is a checklist that can be encoded, so that a
change tool rejects risky tickets before they reach the CAB. The job here is to implement that gate and
produce an ordered fix list for the author.

## Task
A change record has fields `key: value` (one per line). Evaluate the rules in order; the first failing
rule stops evaluation with its code:
1. `R01 title` must be present, 10..80 chars.
2. `R02 risk` must be one of `low medium high critical`.
3. `R03 window` must match `DDD HH:MM-HH:MM` where DDD is a weekday abbreviation (Mon Tue Wed Thu Fri
   Sat Sun), HH in 00..23, MM in 00..59, and the end time is strictly after the start time (same day).
4. `R04 rollback` must be present and contain at least 2 lines starting with a digit and a dot (steps).
5. `R05 devices` must be a comma-separated list of >= 1 names `[a-z0-9-]+` with no duplicates.
6. `R06 redundancy` must be `yes` or `no`; if `risk` is `high` or `critical` then redundancy must be `yes`.
7. `R07 approval` must list at least 1 approver; if risk is `critical` there must be at least 2 approvers
   (comma separated).
8. `R08 maintenance` must match `DDD HH:MM-HH:MM` and the change `window` must fall inside it (same
   weekday, start >= maintenance start, end <= maintenance end).
If all rules pass, print `APPROVED` and the devices in sorted order.

## Input
Lines `key: value` (key is one of the above, no spaces around the key, exactly one space after the
colon; the value may be empty). 1..30 lines; duplicates of a key: the last one wins. Missing keys are
allowed (the rule fails). Values <= 200 chars.

## Output
If a rule fails: `REJECT <code> <reason>` where reason is the rule text above (short form: see sample).
If all pass: `APPROVED` then `devices <sorted, comma-separated>`.

## Sample
Input:
```text
title: Replace uplink optics on edge-01
risk: high
window: Sat 02:00-04:00
rollback: 1. Re-seat original optic. 2. Verify link with show interface.
devices: edge-01, core-02, edge-01
redundancy: yes
approval: net-lead
maintenance: Sat 01:00-05:00
```
Output:
```text
REJECT R05 devices must be unique names
```

## Notes
Parse into a dict with `split(':', 1)`. Validate the time window with a small function that returns
(start_min, end_min, weekday) or None; reuse it for `window` and `maintenance`. Rules must be evaluated
in numeric order; the first failure wins. O(1).
