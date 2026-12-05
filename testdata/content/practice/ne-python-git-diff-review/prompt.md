# Review a Unified Diff of Device Configs

Device configurations kept in Git are reviewed as unified diffs before they are pushed to the production
loader. A pre-commit gate parses the diff and reports, per file, how many lines were added and removed, and
whether a file was created, deleted or only modified. Doing this by eye is error-prone; a small parser is the
first automation most network engineers write.

## Task
1. Parse a unified diff (`git diff` style) from stdin.
2. For every file in order of first appearance print `path +A -R` where A is the number of `+` lines and R the
   number of `-` lines belonging to that file's hunks.
3. If the file was created (its `---` line is `--- /dev/null`) print `path +A -R new`; if deleted
   (`+++ /dev/null`) print `path +A -R deleted`.
4. After all files print `files F` (number of files), `added T` (total + lines), `removed U` (total - lines).

## Input
A unified diff. File headers are:
```
diff --git a/<path> b/<path>
--- a/<path>        (or --- /dev/null)
+++ b/<path>        (or +++ /dev/null)
@@ -l,c +l,c @@
<content lines>
```
Content lines start with a single space (context), `+` or `-`. Lines starting with `+++ ` or `--- ` immediately
after the `diff --git` line are file headers, not content. Total input <= 2000 lines, each <= 200 chars. Paths
contain no spaces.

## Output
One line per file in appearance order, then the three summary lines, in the order `files`, `added`, `removed`.
No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
diff --git a/rtr1/interfaces.conf b/rtr1/interfaces.conf
--- a/rtr1/interfaces.conf
+++ b/rtr1/interfaces.conf
@@ -1,4 +1,5 @@
 interface eth0
- ip address 10.20.0.1/24
+ ip address 10.20.0.2/24
  no shutdown
+ mtu 1500
diff --git a/rtr1/snmp.conf b/rtr1/snmp.conf
--- /dev/null
+++ b/rtr1/snmp.conf
@@ -0,0 +1,2 @@
+snmp community public
+snmp location dc1
```
Output:
```text
rtr1/interfaces.conf +2 -1
rtr1/snmp.conf +2 -0 new
files 2
added 4
removed 1
```

## Notes
Track state: `in_hunk` becomes true after an `@@` line and false at the next `diff --git` line. Count `+`/`-`
only while `in_hunk` is true; that alone excludes the `+++`/`---` headers. O(lines).
