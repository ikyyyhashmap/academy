# MFT Record Timeline from Filesystem Metadata

A disk image extracted with a tool such as The Sleuth Kit yields file records with four NTFS timestamps: modified (`M`), entry modified (`E`), accessed (`A`) and created (`C`). Investigators sort these into a timeline to see what was written, executed and deleted around the time of an incident. The zero timestamp `1601-01-01 00:00:00` means the field was never set and must be ignored.

## Task

Read `N` records `path|M|E|A|C` where each timestamp is `YYYY-MM-DD HH:MM:SS` or `1601-01-01 00:00:00`.

Build the list of events `(timestamp, type, path)` for every non-zero timestamp, with type letters `M`, `E`, `A`, `C`.

Sort events by timestamp ascending; events with the same timestamp are ordered by type in the order `C`, `M`, `E`, `A` (the natural order of a file being created, written, and its entry updated), then by path ascending.

Print every event as `timestamp type path`.

Then print `FIRST path` with the path of the earliest event and `LAST path` with the path of the latest event (ties broken by the sorted order above).

## Input

Line 1: `N`.
Next `N` lines: one record each. Paths contain no spaces.

```text
2
C:/win/bad.exe|2026-02-01 10:00:05|2026-02-01 10:00:05|1601-01-01 00:00:00|2026-02-01 10:00:02
C:/win/notes.txt|2026-02-01 09:59:00|2026-02-01 10:00:05|2026-02-01 10:00:05|2026-02-01 09:58:00
```

Constraints: `1 <= N <= 5000`. Timestamps are valid.

## Output

One line per event, then the `FIRST` and `LAST` lines. Single spaces.

## Sample
Input:
```text
2
C:/win/bad.exe|2026-02-01 10:00:05|2026-02-01 10:00:05|1601-01-01 00:00:00|2026-02-01 10:00:02
C:/win/notes.txt|2026-02-01 09:59:00|2026-02-01 10:00:05|2026-02-01 10:00:05|2026-02-01 09:58:00
```

Output:
```text
2026-02-01 09:58:00 C C:/win/notes.txt
2026-02-01 09:59:00 M C:/win/notes.txt
2026-02-01 10:00:02 C C:/win/bad.exe
2026-02-01 10:00:05 M C:/win/bad.exe
2026-02-01 10:00:05 E C:/win/bad.exe
2026-02-01 10:00:05 E C:/win/notes.txt
2026-02-01 10:00:05 A C:/win/notes.txt
FIRST C:/win/notes.txt
LAST C:/win/notes.txt
```
