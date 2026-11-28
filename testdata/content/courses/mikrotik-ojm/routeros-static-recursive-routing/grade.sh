#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab prefix required}"
podman exec "${PREFIX}-r1" ip route show | grep -q "default"
