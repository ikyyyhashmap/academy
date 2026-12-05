# ATT&CK Emulation Plan Scheduler

An adversary emulation plan replays a documented threat actor's behaviours as atomic tests, each mapped to a MITRE ATT&CK technique, on a subset of hosts. Each test needs a platform (`windows`, `linux`, `aws`), takes a fixed number of minutes, and has a list of technique ids it exercises. The emulation engineer schedules tests so that each technique is covered at least once on every platform the actor targets, within the engagement window, and without running two cleanup-sensitive tests back to back.

## Task

Read `N` tests `name|platform|minutes|techniques` and the target list `platforms=windows,linux` (line `N+1`). Then `W`, the engagement window in minutes (line `N+2`).

A test is needed if its platform is in the target list and at least one of its techniques is not yet covered on that platform. Greedily schedule tests in this order: sort needed tests by `minutes` ascending, then name ascending; take each test in turn if it covers at least one uncovered technique for its platform and fits in the remaining window; mark its techniques covered for its platform.

Print each scheduled test as `SCHEDULE name platform techniques_covered`, where `techniques_covered` lists only the techniques that were newly covered, in the order they appear in the input, joined by commas. Then print `COVERED platform n/total` for each target platform, where total is the number of distinct techniques that appear on any test for that platform. Finally `WINDOW-USED m`.

## Input

As described.

```text
2
t1|windows|10|T1059,T1053
t2|linux|5|T1059
platforms=windows,linux
15
```

Constraints: `1 <= N <= 200`, `1 <= W <= 10^4`, `1 <= minutes <= 500`.

## Output

Lines as described. Single spaces, no trailing commas.

## Sample
Input:
```text
2
t1|windows|10|T1059,T1053
t2|linux|5|T1059
platforms=windows,linux
15
```

Output:
```text
SCHEDULE t2 linux T1059
SCHEDULE t1 windows T1059,T1053
COVERED windows 2/2
COVERED linux 1/1
WINDOW-USED 15
```
