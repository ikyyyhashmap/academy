# Linux Forensics, Persistence & Memory Triage

## Overview
When a Linux host is compromised, attackers often delete their on-disk binary while keeping the process running in memory (`/proc/<pid>/exe (deleted)`), hide payloads in `/dev/shm`, or establish persistence via systemd units, cron jobs, `LD_PRELOAD`, or SSH `authorized_keys`. In this lab, you will perform live DFIR triage on a compromised host, recover an unlinked malicious binary from `/proc`, and extract the flag.

## Learning Objectives
- Hunt for **fileless / unlinked** processes via `/proc/*/exe` and `/proc/*/maps`.
- Audit common Linux persistence mechanisms: `systemd` units, `/etc/cron*`, `/etc/ld.so.preload`, and PAM/SSH configs.
- Inspect network sockets (`ss -antup`) and correlate them with process command lines and open file descriptors.
- Recover deleted binaries or in-memory artifacts safely for analysis.

## Lab Scenario
An alert fired for suspicious outbound beaconing from a Linux application server, but the SOC analyst found no suspicious files in `/tmp` or `/var/tmp`. Your task is to:
1. Identify the running process with a `(deleted)` executable or anomalous memory mapping.
2. Recover the binary from `/proc/<pid>/exe` and inspect its strings/environment.
3. Locate the attacker's persistence mechanism and extract the flag.

## Key Commands & Concepts

### 1. Hunting Unlinked & Hidden Processes
```bash
# Find processes whose on-disk binary was deleted
ls -al /proc/*/exe 2>/dev/null | grep '(deleted)'

# Inspect process command line, environment, and open files
PID=<target_pid>
tr '\0' ' ' < /proc/$PID/cmdline; echo
ls -la /proc/$PID/fd
cat /proc/$PID/maps | grep -E 'rwx|/dev/shm|/tmp'
```

### 2. Recovering a Deleted Binary from `/proc`
```bash
# Copy the in-memory executable image to an analysis directory
cp /proc/$PID/exe /tmp/recovered_bin
file /tmp/recovered_bin
strings /tmp/recovered_bin | grep -iE 'flag|http|beacon'
```
As long as the process is running, the kernel keeps its inode alive, allowing full recovery via `/proc/$PID/exe`.

### 3. Persistence Audit Checklist
```bash
# Check recently modified systemd units and cron jobs
find /etc/systemd/system /lib/systemd/system -type f -mtime -7 2>/dev/null
ls -la /etc/cron* /var/spool/cron/crontabs 2>/dev/null
cat /etc/ld.so.preload 2>/dev/null
```

## Verification Checklist
- [ ] Located the `(deleted)` process in `/proc/*/exe`.
- [ ] Recovered the binary and identified its persistence mechanism.
- [ ] Extracted and submitted the flag.
