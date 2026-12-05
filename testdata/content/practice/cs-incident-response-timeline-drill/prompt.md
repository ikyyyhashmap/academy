# Incident Timeline Builder With MTTA and MTTR

During an incident the chat, pager and ticket systems each emit timestamped events out of order. Before a postmortem can be written, the incident commander needs a single chronological timeline and the two numbers every review asks for: time to acknowledge and time to resolve.

## Task

Given N events, each with an ISO-8601 UTC timestamp, an event type and an actor:

1. Sort the events chronologically. Events with identical timestamps keep their input order.
2. Compute MTTA: seconds from the earliest `detect` event to the earliest `ack` event.
3. Compute MTTR: seconds from the earliest `detect` event to the earliest `resolve` event.
4. Print the sorted timeline.

## Input

First line: an integer `N`. Then `N` lines, each with three space-separated fields:

```text
N
<timestamp> <type> <actor>
```

`<timestamp>` is `YYYY-MM-DDTHH:MM:SSZ` (always UTC, no fractional seconds, valid calendar dates, all within the same month). `<type>` is one of `detect`, `ack`, `mitigate`, `resolve`, `note`. `<actor>` is a token without spaces.

Constraints: `1 <= N <= 10^5`. There is at least one `detect`, one `ack` and one `resolve` event.

## Output

Print exactly `N + 3` lines:

```text
MTTA <seconds>
MTTR <seconds>
EVENTS <N>
<timestamp> <type> <actor>   (N lines, in chronological order)
```

Seconds are integers. No blank lines. Each line ends with a single newline.

## Sample

Input:
```text
6
2026-03-01T10:15:00Z detect alice
2026-03-01T10:30:00Z mitigate bob
2026-03-01T10:10:00Z note carol
2026-03-01T10:05:00Z detect dave
2026-03-01T10:20:00Z ack erin
2026-03-01T11:00:00Z resolve alice
```

Output:
```text
MTTA 900
MTTR 3300
EVENTS 6
2026-03-01T10:05:00Z detect dave
2026-03-01T10:10:00Z note carol
2026-03-01T10:15:00Z detect alice
2026-03-01T10:20:00Z ack erin
2026-03-01T10:30:00Z mitigate bob
2026-03-01T11:00:00Z resolve alice
```

## Notes

- The fixed-width `YYYY-MM-DDTHH:MM:SSZ` format sorts lexicographically, so you may sort on the string directly; parsing to seconds is still needed for MTTA/MTTR.
- Use a stable sort (or include the input index as a tie-breaker) so equal timestamps keep input order.
- O(N log N) is expected. Note that MTTA and MTTR use the earliest event of each type, not any later duplicate page or "resolved again" entry.
