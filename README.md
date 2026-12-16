<div align="center">

# 🌊 AquaPanel

**Next-generation Xray management platform**

A modern, self-hosted control panel for [Xray-core](https://github.com/XTLS/Xray-core) — manage inbounds, clients, subscriptions, traffic, billing and more from a beautiful turquoise web UI.

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![React Version](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Linux%20amd64%20%7C%20arm64-success)]()

</div>

---

## ✨ Features

### Core Management
- **🔄 Xray auto-install** — on first run, AquaPanel detects whether Xray-core is installed and installs it automatically (official `Xray-install` script), then generates config and starts it.
- **📥 Inbound management** — full CRUD for VLESS, VMess, Trojan and Shadowsocks inbounds with live config generation, port conflict detection and protocol/transport compatibility validation.
- **👥 Client management** — per-inbound clients with UUID/password, traffic limits (`total_gb`), expiry dates, IP limits, tags and groups. Bulk enable/disable/delete and reset-traffic.
- **🔗 Share links & QR codes** — one-click share-link generation and QR codes for every client, plus import existing `vless://`, `vmess://`, `trojan://`, `ss://` URIs.
- **📡 Subscriptions** — token-based subscription URLs (`/s/<token>`) with configurable templates, multi-inbound aggregation and per-client renewal.

### Protocols & Transports
| Protocol | Security | Transports |
|----------|----------|------------|
| VLESS | none / TLS / Reality / XTLS | tcp, ws, grpc, http, httpupgrade, xhttp, h2, quic |
| VMess | none / TLS | tcp, ws, grpc, http, httpupgrade, xhttp, h2, quic |
| Trojan | none / TLS | tcp, ws, grpc, http, httpupgrade, xhttp, h2, quic |
| Shadowsocks | — | tcp, ws, grpc |

### Operations
- **📊 Real-time dashboard** — CPU, memory, disk, network and per-core telemetry via SSE stream, plus Xray health, uptime and traffic charts.
- **🛡️ Auto-expire & traffic enforcement** — background workers disable clients past their expiry or traffic cap and push stats from Xray's API.
- **💾 Backups & restore** — one-click SQLite snapshots with download and restore.
- **📜 Activity logs** — every admin action is recorded with actor, target and timestamp.
- **🔔 Notifications** — in-app notification center.
- **🌐 Multi-node** — register remote Xray nodes and monitor their health.
- **🔐 Certificates** — Let's Encrypt / certbot integration for TLS.

### Security & Auth
- **🔐 JWT auth** with refresh, **TOTP 2FA**, session management and revocable API keys.
- **🧑‍💼 Multi-admin** with roles (`superadmin` / `admin`).
- **🔒 Hardened systemd unit** — runs as a dedicated unprivileged user with `ProtectSystem`, `ProtectHome`, `PrivateTmp`, `NoNewPrivileges`.
- **🔑 CLI password reset** — recover access without the web UI.

### Billing (optional)
- **📦 Packages** — define sellable traffic/duration packages.
- **🛒 Orders & payments** — order workflow with verify/reject and payment tracking.
- **🎟️ Discount codes** — percentage or fixed discounts.

### UI / UX
- 🎨 Turquoise "Aqua" dark theme with animated gradients, glow effects and smooth transitions.
- ⌨️ Command palette (`Ctrl`/`Cmd` + `K`) for instant navigation.
- 📱 Fully responsive — works on phone, tablet and desktop.
- ⚡ Single binary — frontend is embedded, no external files needed.

---

## 🏗️ Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.23, [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io), SQLite |
| Frontend | React 18, TypeScript, [Vite](https://vitejs.dev), [Tailwind CSS](https://tailwindcss.com) |
| Charts | [Recharts](https://recharts.org) · Animation: [Framer Motion](https://www.framer.com/motion) |
| Auth | JWT + bcrypt + TOTP ([pquerna/otp](https://github.com/pquerna/otp)) |
| Proxy | [Xray-core](https://github.com/XTLS/Xray-core) |
| Packaging | Single self-extracting installer, embedded `//go:embed` SPA |

---

## 📦 Installation

### One-command installation (Ubuntu / Debian)

Install the latest `main` branch directly from source with a single command:

```bash
curl -fsSL https://raw.githubusercontent.com/S1rChips/AquaPanel/main/scripts/install/quick-install.sh | sudo bash
```

The installer detects your CPU architecture, installs the required build tools (Go and Bun), builds the frontend and backend, installs AquaPanel, and starts the systemd service.

**Safe update behavior:** existing AquaPanel config and database are preserved, an existing systemd service file is left unchanged, and the previous binary is backed up for rollback if startup fails. This quick installer does not install or modify Xray, Nginx, firewall rules, or ports 80/443. It currently supports Ubuntu and Debian.

AquaPanel ships as a **single self-extracting installer** — one file, no extra downloads.

### Quick start (recommended)

Download the installer for your architecture, then:

```bash
chmod +x aquapanel-[VERSION]-linux-amd64.install
sudo ./aquapanel-[VERSION]-linux-amd64.install
```

The installer will:
1. Install dependencies (`curl`, `sqlite3`, `nginx`, `certbot`, …)
2. Create a dedicated `aquapanel` service user
3. Extract the binary to `/usr/local/bin/aquapanel`
4. Install **Xray-core** automatically if missing
5. Write the default config to `/etc/aquapanel/aquapanel.conf`
6. Install & start the `aquapanel` systemd service
7. Open the panel at `http://<server-ip>:5432`

**Default login:** `admin` / `admin` — **change it immediately** (see [Reset password](#-reset-password)).

> **Don't forget the firewall:**
> ```bash
> sudo ufw allow 5432/tcp   # panel
> sudo ufw allow 80,443/tcp # if using TLS / reverse proxy
> # plus any inbound ports you configure (e.g. 443 for VLESS+Reality)
> ```

### Choose the right file

| File | Architecture | Use case |
|------|--------------|----------|
| `aquapanel-[VERSION]-linux-amd64.install` | x86-64 | Most VPS / dedicated servers (Intel, AMD) |
| `aquapanel-[VERSION]-linux-arm64.install` | ARM64 | Raspberry Pi 4/5, AWS Graviton, Ampere, Oracle ARM |

Not sure? Run `uname -m` on your server — `x86_64` → amd64, `aarch64` → arm64.

---

## 🖥️ CLI Commands

AquaPanel comes with a built-in CLI. Run `aquapanel help` to see all commands:

```
aquapanel [command] [flags]

Commands:
  run, serve            Run the panel server (default)
  install               Install AquaPanel as a system service
  uninstall             Remove AquaPanel service and (optionally) all data
  reset-password        Reset admin username and password
  status                Show service status
  version               Print version info
  help                  Show this help
```

### Reset password

Recover access if you forgot the admin password — no web UI needed:

```bash
# Interactive (password is hidden while typing):
sudo aquapanel reset-password

# Non-interactive with flags:
sudo aquapanel reset-password -username admin -password 'MyNewStrongPass!'

# Custom config/data location:
sudo aquapanel reset-password -config /etc/aquapanel/aquapanel.conf -data /var/lib/aquapanel
```

The command:
- Lets you pick which admin to reset (if you have several)
- Sets a new username and password (or auto-generates one)
- **Disables 2FA** for that admin (re-enable from Settings later)
- **Invalidates all active sessions** for the admin
- Prompts you to `systemctl restart aquapanel`

### Install via CLI

If you already have the bare binary, install it as a service:

```bash
sudo aquapanel install -port 5432
```

### Uninstall

```bash
# Remove service + binary, keep data & config:
sudo aquapanel uninstall

# Remove EVERYTHING (data, config, database, logs):
sudo aquapanel uninstall --purge
```

### Service management

```bash
sudo systemctl start aquapanel
sudo systemctl stop aquapanel
sudo systemctl restart aquapanel
sudo systemctl status aquapanel
sudo journalctl -u aquapanel -f        # live logs
```

---

## ⚙️ Configuration

Config lives at `/etc/aquapanel/aquapanel.conf` (JSON):

```json
{
  "listen": "0.0.0.0:5432",
  "data_dir": "/var/lib/aquapanel",
  "log_file": "/var/log/aquapanel/aquapanel.log",
  "log_level": "info",
  "xray_binary": "/usr/local/bin/xray",
  "xray_config": "/var/lib/aquapanel/xray/config.json",
  "xray_assets": "/var/lib/aquapanel/xray/assets",
  "sub_path": "/s",
  "panel_domain": "",
  "tls_enabled": false
}
```

| Key | Description |
|-----|-------------|
| `listen` | Panel listen address (`host:port`) |
| `data_dir` | SQLite DB, Xray config, backups |
| `xray_binary` | Path to Xray-core binary |
| `xray_assets` | Directory for `geoip.dat` / `geosite.dat` |
| `sub_path` | Subscription URL prefix |
| `panel_domain` | Public domain (used for share links / TLS) |
| `tls_enabled` | Enable HTTPS directly on the panel |

**Data directories:**

| Path | Contents |
|------|----------|
| `/var/lib/aquapanel/` | Database, Xray config, backups |
| `/var/lib/aquapanel/db/aquapanel.db` | SQLite database |
| `/var/log/aquapanel/` | Application logs |
| `/etc/aquapanel/aquapanel.conf` | Config file |

---

## 🌐 Behind a reverse proxy (Nginx + TLS)

For production, terminate TLS with Nginx and proxy to AquaPanel:

```nginx
server {
    listen 443 ssl http2;
    server_name panel.example.com;

    ssl_certificate     /etc/letsencrypt/live/panel.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/panel.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:5432;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # SSE metrics stream
    location /api/metrics/stream {
        proxy_pass http://127.0.0.1:5432;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }

    # Subscription endpoint
    location /s/ {
        proxy_pass http://127.0.0.1:5432;
    }
}
```

Get a certificate:
```bash
sudo certbot --nginx -d panel.example.com
```

Then set `panel_domain` to `https://panel.example.com` in the config (or via Settings → Panel).

---

## 🚀 Build from source

### Prerequisites
- Go 1.23+
- Node.js 18+ and npm
- Make (optional)

### Build

```bash
git clone https://github.com/<your-user>/aquapanel.git
cd aquapanel

# Build everything (frontend + backend):
make build

# Or step by step:
cd web && npm install && npm run build && cd ..
go build -ldflags="-X main.version=1.0.3" -o build/aquapanel ./cmd/aquapanel

# Cross-compile:
GOOS=linux GOARCH=arm64 go build -ldflags="-X main.version=1.0.3" \
  -o build/aquapanel-linux-arm64 ./cmd/aquapanel
```

The frontend (`web/dist/`) is embedded into the binary via `//go:embed`, so the final binary is fully self-contained.

### Run in development

```bash
# Terminal 1 — frontend with hot reload
cd web && npm run dev

# Terminal 2 — backend
go run ./cmd/aquapanel run -config dev.conf -data /tmp/aquapanel-dev
```

---

## 🧱 Project structure

```
aquapanel/
├── cmd/aquapanel/          # CLI entrypoint (run/install/uninstall/reset-password)
├── internal/
│   ├── api/                # HTTP server, routes, middleware
│   │   └── handlers/       # Request handlers + DTOs
│   ├── auth/               # JWT, bcrypt, TOTP, sessions, API keys
│   ├── config/             # Config loading & defaults
│   ├── database/           # GORM / SQLite setup
│   ├── migrations/         # Schema migrations + seeding
│   ├── models/             # GORM models (Admin, Inbound, Client, …)
│   ├── subscription/       # Subscription URL service
│   ├── worker/             # Background workers (expire, traffic, backup)
│   └── xray/               # Xray manager, config builder, installer
├── web/                    # React frontend (embedded at build time)
│   ├── src/
│   │   ├── pages/          # 15 pages (Dashboard, Inbounds, Clients, …)
│   │   ├── components/     # Reusable UI components
│   │   ├── api/            # Typed API client
│   │   └── hooks/          # React hooks (auth, etc.)
│   └── dist/               # Built frontend (embedded via go:embed)
├── scripts/install/        # install.sh, systemd unit, nginx conf
└── Makefile
```

---

## 🔧 Troubleshooting

### The site won't load in the browser
The panel listens on `0.0.0.0:5432` by default. If `curl http://localhost:5432` works on the server but the browser can't reach it, **the firewall is blocking the port**:

```bash
# ufw (Ubuntu/Debian)
sudo ufw allow 5432/tcp

# firewalld (RHEL/CentOS/Fedora)
sudo firewall-cmd --add-port=5432/tcp --permanent && sudo firewall-cmd --reload

# iptables
sudo iptables -A INPUT -p tcp --dport 5432 -j ACCEPT
```

Also confirm your cloud provider's security group allows inbound TCP 5432.

### Xray didn't install automatically
The auto-installer needs root and internet access. Install manually:

```bash
bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install
```

Or use the in-panel button: **Xray → Install Xray**.

### Forgot admin password
```bash
sudo aquapanel reset-password
sudo systemctl restart aquapanel
```

### View logs
```bash
sudo journalctl -u aquapanel -f
# or
sudo tail -f /var/log/aquapanel/aquapanel.log
```

### Database is locked / corrupted
Stop the service, back up, then restart:
```bash
sudo systemctl stop aquapanel
sudo cp /var/lib/aquapanel/db/aquapanel.db /var/lib/aquapanel/db/aquapanel.db.bak
sudo systemctl start aquapanel
```

### Reset everything and start fresh
```bash
sudo aquapanel uninstall --purge
sudo ./aquapanel-1.0.3-linux-amd64.install
```

---

## 📜 License

Released under the [MIT License](LICENSE).

## 🙏 Acknowledgements

- [Xray-core](https://github.com/XTLS/Xray-core) — the proxy core
- [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io), [React](https://react.dev), [Vite](https://vitejs.dev), [Tailwind CSS](https://tailwindcss.com), [Recharts](https://recharts.org), [Framer Motion](https://www.framer.com/motion)

---

<div align="center">

**⭐ If AquaPanel helps you, give it a star on GitHub!**

Made with 💧 and Go.

</div>
