# TCP Socket Server Concurrency & epoll Backpressure

## Overview
High-throughput network servers rely on non-blocking I/O multiplexing (`epoll` on Linux) and bounded connection queues to handle tens of thousands of concurrent clients without thread-per-connection overhead. When `listen()` backlogs overflow, `SO_REUSEADDR` is misconfigured, or slow readers stall write buffers, servers drop connections or deadlock. In this lab, you will diagnose a stalled TCP server using `ss`, `strace`, and `/proc/net/tcp`, fix the event-loop bottleneck, and recover the flag.

## Learning Objectives
- Distinguish between the kernel **SYN queue** (`tcp_max_syn_backlog`) and **accept queue** (`somaxconn` / `listen(backlog)`).
- Inspect socket states (`LISTEN`, `SYN-RECV`, `ESTABLISHED`, `CLOSE-WAIT`, `TIME-WAIT`) and `Recv-Q`/`Send-Q` with `ss`.
- Understand edge-triggered (`EPOLLET`) vs. level-triggered (`EPOLLLT`) `epoll` semantics and `EAGAIN`/`EWOULDBLOCK` drain loops.
- Diagnose file descriptor exhaustion (`EMFILE`) and `CLOSE-WAIT` leaks.

## Lab Scenario
A custom TCP telemetry server listening on port `9090` is dropping bursty client connections and leaving hundreds of sockets stuck in `CLOSE-WAIT`. Your task is to:
1. Inspect the listening socket's `Recv-Q` / `Send-Q` and kernel `somaxconn` limit using `ss -lnt` and `sysctl`.
2. Trace the server process with `strace` or `/proc/<pid>/fd` to identify why `accept()` and `read()` are stalling.
3. Drain the diagnostic endpoint cleanly and extract the flag.

## Key Commands & Concepts

### 1. Inspecting Socket Queues with `ss`
```bash
# Show listening TCP sockets with Recv-Q (current accept queue) and Send-Q (backlog)
ss -lntp | grep 9090

# Count sockets by state
ss -tan | awk 'NR>1 {print $1}' | sort | uniq -c | sort -rn

# Check kernel accept queue & SYN backlog limits
sysctl net.core.somaxconn net.ipv4.tcp_max_syn_backlog
```
For a `LISTEN` socket, `Recv-Q` is the number of completed connections waiting for `accept()`, and `Send-Q` is the effective `listen()` backlog (`min(backlog, somaxconn)`).

### 2. Diagnosing `CLOSE-WAIT` and FD Leaks
```bash
# List open file descriptors for the server
ls -l /proc/$(pgrep -f tcp-server)/fd | wc -l

# Check per-process FD soft/hard limits
cat /proc/$(pgrep -f tcp-server)/limits | grep "Max open files"

# Trace epoll_wait / accept4 / read syscalls
strace -e trace=epoll_wait,accept4,read,write,close -p $(pgrep -f tcp-server)
```
A growing `CLOSE-WAIT` count means the **remote peer** closed the connection (`FIN` received), but the local application has not called `close()` on the socket.

### 3. `EPOLLET` Drain Rule
When using edge-triggered `epoll` (`EPOLLET`), `epoll_wait` notifies you **only** on state transitions. You must loop `accept()` or `read()` until it returns `-1` with `errno == EAGAIN` or `EWOULDBLOCK`; otherwise, remaining bytes in the kernel buffer will never trigger another wakeup.

## Verification Checklist
- [ ] Identified whether drops were caused by `somaxconn` saturation or `EMFILE` FD exhaustion.
- [ ] Located the `CLOSE-WAIT` / `EPOLLET` drain bug in the server event loop.
- [ ] Connected to the recovered service and submitted the flag.
