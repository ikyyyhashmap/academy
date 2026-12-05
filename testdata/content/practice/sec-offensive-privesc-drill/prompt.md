# Linux Privilege Escalation Vector Ranking

Enumeration scripts on a Linux host list candidate privilege escalation vectors: SUID binaries, capabilities on binaries, world-writable systemd units, cron jobs running as root, scripts in a user-writable PATH directory. Each vector has a reliability and a detection risk. An operator in an authorised lab ranks them to use the most reliable path first; a defender ranks the same list to remove the highest-risk vectors first.

## Task

Read `N` vectors `type|target|extra`:

| type | extra meaning | reliability | noise |
|---|---|---|---|
| suid | binary name (see below) | 6 or 9 | 2 |
| capability | `cap_name` | 7 | 2 |
| cron | `owner` | 6 | 4 |
| writable-service | `service name` | 8 | 3 |
| path-script | `directory` | 5 | 1 |

For `suid` the line has an extra field: `suid|binary|shell|yes|no` where the third field `shell` is `yes` if the binary is a shell or `no` otherwise, and the remaining two fields are unused. Reliability is 9 if `shell=yes`, else 6.

Rank all vectors by `reliability * 10 - noise` descending, then by target ascending. Print each as `rank type target score`. Ranks start at 1; vectors with equal score share the same rank, and the next rank is `rank + number of vectors at that rank` (standard competition ranking).

Then print `HARDEN type` for each distinct type present, in the order the types first appear in the input.

## Input

Line 1: `N`.
Next `N` lines: one vector each.

```text
2
writable-service|backup.service
suid|/usr/bin/find|no|0|0
```

Constraints: `1 <= N <= 5000`. Targets contain no `|`.

## Output

`N` ranked lines, then one `HARDEN` line per distinct type.

## Sample
Input:
```text
2
writable-service|backup.service
suid|/usr/bin/find|no|0|0
```

Output:
```text
1 writable-service backup.service 77
2 suid /usr/bin/find 58
HARDEN writable-service
HARDEN suid
```
