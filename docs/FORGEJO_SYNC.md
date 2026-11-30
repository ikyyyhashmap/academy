# Forgejo Content Sync & Webhook Guide

This guide covers mirroring the Academy content repository to the internal Forgejo instance (`http://172.16.1.52`) and configuring automatic catalog sync via Nomad and Forgejo webhooks.

## 1. Mirror the Git Repository to Forgejo

Push the `main` branch to Forgejo:

```bash
git remote add forgejo http://172.16.1.52:3000/academy/content.git
git push -u forgejo main
```

## 2. Configure Nomad Environment Variables

In the Academy server Nomad job (`deploy/nomad/academy-server.nomad.hcl`), set:

- `CONTENT_REPO_URL`: `http://172.16.1.52:3000/academy/content.git` (or SSH/token-authenticated clone URL)
- `FORGEJO_WEBHOOK_SECRET`: a high-entropy random secret shared with Forgejo

Example using `openssl rand -hex 32`:

```bash
openssl rand -hex 32
```

Deploy or update the Nomad job so `cmd/server` picks up both environment variables.

## 3. Configure the Forgejo Push Webhook

In Forgejo (`http://172.16.1.52:3000/academy/content/settings/hooks`):

1. Click **Add Webhook** → **Forgejo**.
2. **Target URL:** `https://acad.ikyyy.web.id/api/webhooks/forgejo`
3. **HTTP Method:** `POST`
4. **POST Content Type:** `application/json`
5. **Secret:** Paste the exact `FORGEJO_WEBHOOK_SECRET` configured in Nomad.
6. **Trigger On:** **Push Events** (branch filter: `main`).
7. Save and click **Test Delivery** to verify a `200 OK` response from `cmd/server`.
