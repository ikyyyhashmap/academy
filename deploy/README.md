# Datacenter Deployment Guide (`172.16.1.0/24` Lean Nomad + Podman)

## 1. Prepare `dell1` Host Volume
On `dell1`:
```bash
sudo mkdir -p /srv/nomad-data/academy-pg
sudo chown 70:70 /srv/nomad-data/academy-pg
```
Add `deploy/nomad/dell1-host-volume.hcl.snippet` inside `client { ... }` in `/etc/nomad.d/client.hcl` and reload Nomad.

## 2. Build & Push OCI Image to Forgejo (`172.16.1.6:3000`)
```bash
make image
podman login --tls-verify=false 172.16.1.6:3000
make push
```

## 3. Store Secrets in Nomad Variables
```bash
nomad var put nomad/jobs/academy \
  pg_password="$(openssl rand -hex 24)" \
  flag_hmac_secret="$(openssl rand -hex 32)" \
  forgejo_webhook_secret="$(openssl rand -hex 24)"
```

## 4. Deploy PostgreSQL & Control Plane
```bash
make deploy
```

## 5. Initial Content Sync & Seed
Run once inside the running `academy-server` allocation:
```bash
ALLOC_ID=$(nomad job allocs -json academy-server | jq -r '.[0].ID')
nomad alloc exec "$ALLOC_ID" /app/server sync --dir /app/content
nomad alloc exec "$ALLOC_ID" /app/server seed
```

## 6. HAProxy & Forgejo Webhook
- Merge `deploy/haproxy/academy.cfg` into `/etc/haproxy/haproxy.cfg` on `dell2` and `dell1` (`haproxy -c -f /etc/haproxy/haproxy.cfg && sudo systemctl reload haproxy`).
- Point Forgejo repository webhook to `http://172.16.1.6:8085/api/webhooks/forgejo` with the `forgejo_webhook_secret`.
- Schedule `deploy/scripts/backup-pg.sh` on `dell1` to back up PostgreSQL to `/mnt/mfs/backup/restic`.
