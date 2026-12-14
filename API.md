# AquaPanel API Documentation

Base URL: `http(s)://<your-server>:5432/api`

The same catalog is available live from a running panel at **`GET /api/docs`**
(no auth required) — it always matches the installed version.

## Authentication

Two ways to authenticate protected endpoints:

```bash
# 1. JWT — obtain via login, send as bearer token
TOKEN=$(curl -s -X POST http://localhost:5432/api/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["token"])')

curl -s http://localhost:5432/api/dashboard -H "Authorization: Bearer $TOKEN"

# 2. API key — created in the panel (Administrators → API Keys) or via API
curl -s http://localhost:5432/api/dashboard -H "X-API-Key: <your-key>"
```

TOTP 2FA: if enabled for the account, add `"totp": "123456"` to the login body.

## Response shape

```json
{"ok": true,  "data": ...}          // success
{"ok": false, "error": "message"}   // failure (HTTP 4xx/5xx)
```

## Endpoint catalog

### Public

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/login` | Authenticate (`username`, `password`, optional `totp`) → JWT |
| POST | `/api/logout` | Invalidate current session |
| GET | `/api/health` | Liveness + panel version |
| GET | `/api/docs` | Full endpoint catalog (this document, machine readable) |
| GET | `/api/subscription/:token` | Public subscription (base64 / JSON / Clash by User-Agent) |

### Account & security

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/me` | Current admin profile |
| POST | `/api/change-password` | Change own password |
| POST | `/api/2fa/setup` | Generate TOTP secret + QR |
| POST | `/api/2fa/verify` | Confirm TOTP enrollment |
| POST | `/api/2fa/disable` | Disable TOTP |
| GET | `/api/sessions` | List active sessions |
| DELETE | `/api/sessions/:id` | Revoke a session |
| GET | `/api/api-keys` | List API keys |
| POST | `/api/api-keys` | Create API key `{name}` → full key returned |
| DELETE | `/api/api-keys/:id` | Revoke API key |

### Monitoring

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/dashboard` | Aggregate stats (inbounds, clients, traffic, system) |
| GET | `/api/metrics/stream` | SSE live CPU/RAM/disk/network stream |
| GET | `/api/traffic/history` | Traffic history buckets |
| GET | `/api/activities` | Activity log (`?limit=`) |
| GET | `/api/notifications` | In-app notifications |
| POST | `/api/notifications/:id/read` | Mark notification read |

### Xray engine

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/xray/status` | Process status (pid, uptime, version) |
| POST | `/api/xray/start` \| `stop` \| `restart` | Process control |
| POST | `/api/xray/validate` | Validate config with `xray -test` |
| POST | `/api/xray/regenerate` | Rebuild config.json from the database |
| POST | `/api/xray/install` | Install/update Xray-core |
| GET | `/api/xray/logs` | Recent Xray logs |

### Inbounds

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/inbounds` | List (`?search=`) |
| POST | `/api/inbounds` | Create — full validation: protocol × transport × security matrix, port conflicts |
| GET | `/api/inbounds/:id` | Detail incl. clients |
| PUT | `/api/inbounds/:id` | Update |
| DELETE | `/api/inbounds/:id` | Delete |
| POST | `/api/inbounds/import` | Import `vless://` `vmess://` `trojan://` `ss://` URI |
| POST | `/api/inbounds/bulk` | Bulk enable/disable/delete |

Inbound create/update accepts: `remark`, `protocol` (vless/vmess/trojan/shadowsocks),
`port`, `listen_ip`, `listen_domain`, `network` (tcp/ws/grpc/http/httpupgrade/xhttp/h2/quic),
`security` (none/tls/reality), `tls{}`, `reality{}`, `transport{}`, `enable`, `total`,
`expiry` plus 3x-ui compatible aliases (`settings`, `flow`, `fp`, `pbk`, `sid`, …).

### Clients

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/clients` | List (`?inbound_id=&search=`) |
| POST | `/api/clients` | Create (UUID/password, `total_gb`, expiry, IP limit, tags, groups) |
| GET | `/api/clients/:id` | Detail incl. share links + QR |
| PUT | `/api/clients/:id` | Update |
| DELETE | `/api/clients/:id` | Delete |
| POST | `/api/clients/:id/reset-traffic` | Reset traffic counters |
| POST | `/api/clients/:id/renew` | Extend expiry / traffic |
| GET | `/api/clients/:id/online-ips` | Currently connected IPs |
| POST | `/api/clients/bulk` | Bulk operations |

### Subscriptions

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/subscriptions` | List tokens |
| GET | `/api/sub-templates` | List templates |
| PUT | `/api/sub-templates/:id` | Edit template |

Public URL format: `http(s)://<host>/s/<token>` — the response format is
selected by `User-Agent`: `clash` → Clash YAML, `v2ray` → JSON, otherwise base64 links.
`Subscription-Userinfo` headers carry traffic/expiry for client apps.

### System

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/settings` · PUT | Settings map persisted in the database |
| GET | `/api/logs` | `?category=&level=&limit=` |
| GET/POST | `/api/backups` | List / create SQLite snapshot |
| POST | `/api/backups/:id/restore` | Restore a backup |
| GET | `/api/update/check` | Compare installed version with the latest GitHub Release |
| GET/POST | `/api/nodes` | Remote nodes + health |
| GET/POST | `/api/certificates` | TLS certificates |
| GET/POST | `/api/packages` · `/api/orders` | Billing (packages, orders, verify/reject) |
| GET/POST | `/api/admins` | Administrators (roles: `superadmin`, `admin`) |
| GET/POST | `/api/outbounds` · `/api/routing-rules` | Xray outbounds & routing rules |

## CLI equivalents

```bash
aquapanel update --check          # same as GET /api/update/check
aquapanel update                  # download + install new release, restart service
aquapanel ssl -domain panel.example.com -email you@example.com   # HTTPS setup
aquapanel reset-password          # recover admin access
aquapanel status                  # systemd status + binary info
```

## Rate limiting

All `/api` routes pass through a per-IP rate limiter (tune via the
`security.rate_limit` setting, requests/minute).
