#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab prefix required}"
podman exec "${PREFIX}-pe1" vtysh -c "show bgp summary" | grep -q "Established"
