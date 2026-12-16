# Linux build and installation

## Build installers locally

Requirements: Go 1.23+, Bun, Git, and a Linux/macOS build host.

Run:

    bash scripts/build-installer.sh

The command builds the embedded React app, cross-compiles Linux/amd64 and
Linux/arm64 binaries, and packages both self-extracting installers plus
source-inclusive tarballs into `build/`.

## Install from source on Ubuntu 22.04+ / Debian 12+

    curl -fsSL https://raw.githubusercontent.com/S1rChips/AquaPanel/main/scripts/install/source-install.sh -o install-aquapanel.sh
    sudo bash install-aquapanel.sh

The source installer:
- supports amd64 and arm64;
- installs build dependencies and isolated Go/Bun toolchains when missing;
- builds the frontend and backend on the target machine;
- preserves existing AquaPanel configuration and data;
- does not open firewall ports, edit Nginx, or install/stop/reconfigure Xray by default;
- creates a unique initial administrator password for a fresh SQLite installation
  and saves it in `/root/aquapanel-credentials.txt` (mode 0600).

To change the panel port:

    sudo env AQUAPANEL_PORT=6543 bash install-aquapanel.sh

For an explicit Xray installation, set `AQUAPANEL_SKIP_XRAY=0`.
For explicit firewall changes, set `AQUAPANEL_SKIP_FIREWALL=0`.
For Nginx snippet installation, set `AQUAPANEL_INSTALL_NGINX_CONF=1`.

For an existing AquaPanel installation, the installer refuses to replace the
binary unless `AQUAPANEL_UPGRADE=1` is set. Config and database files are
preserved; back up the database before upgrades.

## Build artifacts in GitHub Actions

Pushes to the main branch and the installer branch run the Linux build workflow.
The workflow uploads the two `.install` files, source archives, and raw binaries
as a 30-day Actions artifact. The CI job runs `go test ./...` before packaging.

## Important implementation scope

The current repository uses SQLite by default and supports PostgreSQL through
the database DSN. The repository's development-status document lists the
Telegram polling worker, remote node agent, Xray per-client stats API, and
payment gateway integrations as unfinished. A successful build does not mean
those roadmap items are implemented.
