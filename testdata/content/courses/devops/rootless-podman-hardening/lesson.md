# Rootless Podman & Container Hardening

## Overview
Running containers as root—or with `--privileged`, `CAP_SYS_ADMIN`, or writable host mounts—turns any application vulnerability into a host-level compromise. Rootless Podman leverages user namespaces (`uid_map` / `subuid`), capability dropping, read-only root filesystems, and `no-new-privileges` to isolate workloads with minimal host trust.

## Learning Objectives
- Verify user namespace mappings (`/proc/self/uid_map`, `/etc/subuid`) in rootless Podman.
- Audit running containers for dangerous capabilities, host mounts, and privilege escalation flags.
- Apply least-privilege hardening: `--cap-drop=ALL`, `--security-opt=no-new-privileges`, `--read-only`, and `--tmpfs`.
- Diagnose permission issues caused by UID remapping on bind mounts (`:Z` / `--userns=keep-id`).

## Lab Scenario
A developer deployed a container configuration in `/opt/podman-audit/` with several security regressions (excessive capabilities, writable rootfs, and a risky bind mount). Your task is to:
1. Audit the container's runtime configuration using `podman inspect`.
2. Identify the misconfigured privilege boundary.
3. Relaunch or query the hardened container profile to retrieve the verification flag.

## Key Commands & Concepts

### 1. Inspecting Container Security Posture
```bash
# Check user namespace mapping inside a container
podman exec <container> cat /proc/self/uid_map

# Inspect capabilities, Privileged flag, and ReadonlyRootfs
podman inspect <container> --format '{{.HostConfig.Privileged}} {{.HostConfig.CapAdd}} {{.HostConfig.ReadonlyRootfs}} {{.HostConfig.SecurityOpt}}'
```

### 2. Least-Privilege Rootless Run Flags
```bash
podman run -d --name hardened-app \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=64m \
  --pids-limit=128 \
  --memory=256m \
  forgejo.lan/academy/app:latest
```
- `--cap-drop=ALL`: Removes all Linux capabilities (add back only what is strictly needed, e.g., `--cap-add=NET_BIND_SERVICE`).
- `--security-opt=no-new-privileges:true`: Prevents setuid/setgid binaries from elevating privileges.
- `--read-only`: Makes the container root filesystem immutable; pair with `--tmpfs` for ephemeral scratch.

## Verification Checklist
- [ ] Audited the container's `CapAdd`, `Privileged`, and `SecurityOpt` settings.
- [ ] Verified rootless UID mapping in `/proc/self/uid_map`.
- [ ] Applied hardened flags and retrieved the verification flag.
