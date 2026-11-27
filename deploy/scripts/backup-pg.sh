#!/usr/bin/env bash
set -euo pipefail

# Stream PostgreSQL custom-format dump into Restic on MooseFS (/mnt/mfs/backup/restic).
# Requires RESTIC_PASSWORD_FILE (or RESTIC_PASSWORD) in environment.

REPO="${RESTIC_REPOSITORY:-/mnt/mfs/backup/restic}"
CONTAINER_NAME="${PG_CONTAINER:-$(podman ps --filter 'name=postgres' --format '{{.Names}}' | head -n1)}"

if [[ -z "${CONTAINER_NAME}" ]]; then
  echo "error: no running postgres container found" >&2
  exit 1
fi

podman exec "${CONTAINER_NAME}" pg_dump -U academy -d academy --format=custom \
  | restic -r "${REPO}" backup --stdin --stdin-filename academy-pg.dump --tag academy-pg
