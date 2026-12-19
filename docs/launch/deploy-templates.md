# Deploy templates

These are starting points for the owner to test on each platform. The container contract is the same everywhere:

- Image: `ghcr.io/yanstd888/9routerx:latest`
- Port: `20128`
- Persistent path: `/data` (set `DATA_DIR=/data`)
- Bind inside the container: `HOST=0.0.0.0` (the platform proxy must reach it)
- Health check: `GET /health`
- SQLite lives at `/data/db/data.sqlite`

Set `ROUTER_MASTER_KEY` before first start and back it up. It seals provider credentials and browser sessions; losing it means reconnecting providers. Change the dashboard password from the default `123456` immediately.

## Security first

Binding `0.0.0.0` makes the dashboard reachable from the platform network. Put it behind the platform's auth, a private network, or a tunnel, and never expose an unauthenticated instance to the public internet.

## Render

Use a Docker web service with a persistent disk mounted at `/data`.

```yaml
services:
  - type: web
    name: 9routerx
    env: docker
    dockerfilePath: ./Dockerfile
    healthCheckPath: /health
    envVars:
      - key: HOST
        value: 0.0.0.0
      - key: PORT
        value: "20128"
      - key: DATA_DIR
        value: /data
    disk:
      name: 9router-data
      mountPath: /data
      sizeGB: 1
```

Verify the current `render.yaml` schema against Render's docs before applying. The repo also has `wiki/deploy-render-vps.md` for a VPS-based Render deployment.

## Railway

The repository ships a [`railway.json`](../../railway.json) that builds the `Dockerfile`, probes `/health`, keeps a single replica and restarts on failure.

1. Create a Railway service from this repository and deploy it.
2. Add a volume mounted at `/data` (Railway attaches volumes in the dashboard, not in `railway.json`).
3. Set the variables below.
4. In **Settings → Networking**, generate a domain and point it at port `20128`.

| Variable | Value | Required |
|---|---|---|
| `HOST` | `0.0.0.0` | yes |
| `PORT` | `20128` | yes |
| `DATA_DIR` | `/data` | yes |
| `ROUTER_MASTER_KEY` | a long random value | optional, recommended |

`ROUTER_MASTER_KEY` seals provider credentials and browser sessions at rest. Set it before the first start and back it up: losing it means reconnecting providers. The SQLite database lives at `/data/db/data.sqlite`; without the volume it disappears on redeploy. Never commit real keys or secrets to `railway.json` or the repository.

```json
{
  "$schema": "https://railway.app/railway.schema.json",
  "build": { "builder": "DOCKERFILE", "dockerfilePath": "Dockerfile" },
  "deploy": {
    "healthcheckPath": "/health",
    "restartPolicyType": "ON_FAILURE",
    "restartPolicyMaxRetries": 10,
    "numReplicas": 1
  }
}
```

## Fly.io

```toml
app = "9routerx"
primary_region = "sin"

[build]
  dockerfile = "Dockerfile"

[env]
  HOST = "0.0.0.0"
  PORT = "20128"
  DATA_DIR = "/data"

[[mounts]]
  source = "9router_data"
  destination = "/data"

[http_service]
  internal_port = 20128
  force_https = true
  auto_stop_machines = false
  auto_start_machines = true
  min_machines_running = 1

[[vm]]
  memory = "1gb"
```

Create the volume first: `fly volumes create 9router_data --size 1`.

## Coolify

1. New resource → Docker image → `ghcr.io/yanstd888/9routerx:latest`.
2. Port `20128`.
3. Persistent storage: volume `/data`.
4. Environment: `HOST=0.0.0.0`, `PORT=20128`, `DATA_DIR=/data`, `ROUTER_MASTER_KEY=...`.
5. Health check: `/health`.

## Unraid

Docker template fields:

| Field | Value |
|---|---|
| Repository | `ghcr.io/yanstd888/9routerx:latest` |
| Network | bridge |
| WebUI | `http://[IP]:[PORT:20128]` |
| Port | `20128` → `20128` |
| Path | `/mnt/user/appdata/9routerx` → `/data` |
| Variable | `HOST=0.0.0.0`, `PORT=20128`, `DATA_DIR=/data` |

Keep the appdata path on a cache-backed share if you care about SQLite latency.
