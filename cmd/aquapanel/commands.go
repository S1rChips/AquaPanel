package main

import (
        "bufio"
        "context"
        "encoding/json"
        "flag"
        "fmt"
        "io"
        "net/http"
        "os"
        "os/exec"
        "path/filepath"
        "runtime"
        "strconv"
        "strings"
        "time"

        "github.com/aquapanel/aquapanel/internal/config"
        "github.com/aquapanel/aquapanel/internal/database"
        "github.com/aquapanel/aquapanel/internal/models"
        "github.com/aquapanel/aquapanel/internal/util"
        "golang.org/x/crypto/bcrypt"
        "golang.org/x/term"
        "gorm.io/gorm"
)

const updateRepo = "S1rChips/AquaPanel"

// githubRelease is the subset of the GitHub release API we need.
type githubRelease struct {
    TagName string `json:"tag_name"`
    Assets  []struct {
        Name string `json:"name"`
        URL  string `json:"browser_download_url"`
        Size int64  `json:"size"`
    } `json:"assets"`
}

// ---- update ----
func cmdUpdate(args []string) {
    fs := flag.NewFlagSet("update", flag.ExitOnError)
    checkOnly := fs.Bool("check", false, "only check for updates, do not install")
    repo := fs.String("repo", updateRepo, "GitHub repository (owner/name)")
    fs.Parse(args)

    fmt.Printf("╔══════════════════════════════════════════╗\n")
    fmt.Printf("║   AquaPanel updater                          ║\n")
    fmt.Printf("╚══════════════════════════════════════════╝\n")
    fmt.Printf("  Current version: %s\n", version)

    // 1. Query latest release
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    req, err := http.NewRequestWithContext(ctx, http.MethodGet,
        "https://api.github.com/repos/"+*repo+"/releases/latest", nil)
    if err != nil {
        fmt.Println("✖ Request error:", err)
        os.Exit(1)
    }
    req.Header.Set("Accept", "application/vnd.github+json")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        fmt.Println("✖ Cannot reach GitHub:", err)
        os.Exit(1)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        fmt.Printf("✖ GitHub API returned %s\n", resp.Status)
        os.Exit(1)
    }
    var rel githubRelease
    body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
    if err != nil {
        fmt.Println("✖ Read error:", err)
        os.Exit(1)
    }
    if err := json.Unmarshal(body, &rel); err != nil {
        fmt.Println("✖ Parse error:", err)
        os.Exit(1)
    }
    latest := strings.TrimPrefix(rel.TagName, "v")
    fmt.Printf("  Latest release:  %s\n", latest)

    if latest == "" || latest == version || !util.VersionGreater(latest, version) {
        fmt.Println("✓ You are already running the latest version.")
        return
    }
    if *checkOnly {
        fmt.Printf("→ Update available: %s → %s\n", version, latest)
        fmt.Println("  Run 'sudo aquapanel update' to install it.")
        return
    }

    // 2. Find the right asset for this platform
    assetName := fmt.Sprintf("aquapanel-linux-%s", runtime.GOARCH)
    var assetURL string
    for _, a := range rel.Assets {
        if a.Name == assetName {
            assetURL = a.URL
            break
        }
    }
    if assetURL == "" {
        fmt.Printf("✖ No asset named %s in release %s.\n", assetName, rel.TagName)
        os.Exit(1)
    }

    // 3. Download to temp file
    fmt.Println("▶ Downloading", assetName, "…")
    dlCtx, dlCancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer dlCancel()
    dreq, err := http.NewRequestWithContext(dlCtx, http.MethodGet, assetURL, nil)
    if err != nil {
        fmt.Println("✖ Request error:", err)
        os.Exit(1)
    }
    dresp, err := http.DefaultClient.Do(dreq)
    if err != nil {
        fmt.Println("✖ Download failed:", err)
        os.Exit(1)
    }
    defer dresp.Body.Close()
    if dresp.StatusCode != http.StatusOK {
        fmt.Printf("✖ Download returned %s\n", dresp.Status)
        os.Exit(1)
    }
    tmpBin, err := os.CreateTemp("", "aquapanel-update-*")
    if err != nil {
        fmt.Println("✖ Temp file error:", err)
        os.Exit(1)
    }
    tmpPath := tmpBin.Name()
    defer os.Remove(tmpPath)
    _, err = io.Copy(tmpBin, dresp.Body)
    closeErr := tmpBin.Close()
    if err != nil || closeErr != nil {
        fmt.Println("✖ Download write error:", err)
        os.Exit(1)
    }
    if err := os.Chmod(tmpPath, 0o755); err != nil {
        fmt.Println("✖ chmod:", err)
        os.Exit(1)
    }

    // 4. Sanity check: must be a Linux executable
    if magic, err := os.OpenFile(tmpPath, os.O_RDONLY, 0); err == nil {
        hdr := make([]byte, 4)
        magic.Read(hdr)
        magic.Close()
        if hdr[0] != 0x7f || hdr[1] != 'E' || hdr[2] != 'L' || hdr[3] != 'F' {
            fmt.Println("✖ Downloaded file is not a valid Linux binary, aborting.")
            os.Exit(1)
        }
    }

    // 5. Replace the installed binary (keep a backup)
    if os.Geteuid() != 0 {
        fmt.Println("✖ Please run as root (use sudo).")
        os.Exit(1)
    }
    if _, err := os.Stat(defBinPath); err == nil {
        backup := defBinPath + ".bak"
        os.Remove(backup)
        if err := os.Rename(defBinPath, backup); err != nil {
            fmt.Println("✖ Cannot back up current binary:", err)
            os.Exit(1)
        }
        fmt.Println("  ✓ Backup saved to", backup)
    }
    if err := copyFile(tmpPath, defBinPath); err != nil {
        fmt.Println("✖ Install failed:", err)
        os.Exit(1)
    }
    os.Chmod(defBinPath, 0o755)

    // 6. Restart the service
    fmt.Println("▶ Restarting service…")
    runCmd("systemctl", "daemon-reload")
    runCmd("systemctl", "restart", defService)
    time.Sleep(2 * time.Second)
    if runCmdOK("systemctl", "is-active", "--quiet", defService) {
        fmt.Println("✓ AquaPanel updated to", latest, "and running.")
    } else {
        fmt.Println("⚠ Service not active — check: systemctl status", defService)
        fmt.Println("  Restore previous binary:", defBinPath+".bak")
    }
}

func runCmdOK(name string, args ...string) bool {
    return exec.Command(name, args...).Run() == nil
}

// ---- ssl ----
// cmdSSL obtains (or renews) a Let's Encrypt certificate via certbot and
// switches the panel config to HTTPS. Works for domains; for bare IPs certbot
// cannot issue certs, so the command explains the self-signed alternative.
func cmdSSL(args []string) {
    fs := flag.NewFlagSet("ssl", flag.ExitOnError)
    cfgPath := fs.String("config", defConfigPath, "config file path")
    domain := fs.String("domain", "", "domain to issue the certificate for (required)")
    email := fs.String("email", "", "Let's Encrypt account email (optional)")
    staging := fs.Bool("staging", false, "use Let's Encrypt staging CA (testing)")
    httpPort := fs.Int("http-port", 80, "port for the ACME standalone challenge")
    fs.Parse(args)

    fmt.Printf("╔══════════════════════════════════════════╗\n")
    fmt.Printf("║   AquaPanel SSL setup                        ║\n")
    fmt.Printf("╚══════════════════════════════════════════╝\n")

    if os.Geteuid() != 0 {
        fmt.Println("✖ Please run as root (use sudo).")
        os.Exit(1)
    }
    if *domain == "" {
        fmt.Println("✖ -domain is required. Example:")
        fmt.Println("   sudo aquapanel ssl -domain panel.example.com -email you@example.com")
        fmt.Println()
        fmt.Println("Note: Let's Encrypt does not issue certificates for bare IP addresses.")
        fmt.Println("Point an A record at this server, then run the command with the domain.")
        os.Exit(1)
    }
    if strings.Contains(*domain, "/") || strings.ContainsAny(*domain, ";|&$`") {
        fmt.Println("✖ Invalid domain value.")
        os.Exit(1)
    }

    if _, err := exec.LookPath("certbot"); err != nil {
        fmt.Println("▶ certbot not found, installing…")
        if commandExists("apt-get") {
            runCmd("apt-get", "update", "-y")
            runCmd("apt-get", "install", "-y", "certbot")
        } else if commandExists("dnf") {
            runCmd("dnf", "install", "-y", "certbot")
        } else if commandExists("yum") {
            runCmd("yum", "install", "-y", "certbot")
        } else {
            fmt.Println("✖ Please install certbot manually, then retry.")
            os.Exit(1)
        }
    }

    fmt.Printf("▶ Issuing certificate for %s (standalone challenge on port %d)…\n", *domain, *httpPort)
    fmt.Println("  Make sure port 80 is reachable and the panel domain A record points here.")
    certbotArgs := []string{
        "certonly", "--standalone", "--agree-tos", "--non-interactive",
        "-d", *domain, "--http-01-port", strconv.Itoa(*httpPort),
    }
    if *email != "" {
        certbotArgs = append(certbotArgs, "-m", *email)
    } else {
        certbotArgs = append(certbotArgs, "--register-unsafely-without-email")
    }
    if *staging {
        certbotArgs = append(certbotArgs, "--staging")
    }
    if err := exec.Command("certbot", certbotArgs...).Run(); err != nil {
        fmt.Println("✖ certbot failed — check that port 80 is open and DNS points to this server.")
        os.Exit(1)
    }

    liveDir := fmt.Sprintf("/etc/letsencrypt/live/%s", *domain)
    certFile := liveDir + "/fullchain.pem"
    keyFile := liveDir + "/privkey.pem"
    if _, err := os.Stat(certFile); err != nil {
        fmt.Println("✖ Certificate files not found at", liveDir)
        os.Exit(1)
    }

    fmt.Println("▶ Updating panel config…")
    cfg, err := config.Load(*cfgPath, defDataDir)
    if err != nil {
        fmt.Println("✖ Config load:", err)
        os.Exit(1)
    }
    cfg.TLSEnabled = true
    cfg.TLSCert = certFile
    cfg.TLSKey = keyFile
    cfg.PanelDomain = "https://" + *domain
    if err := cfg.Save(*cfgPath); err != nil {
        fmt.Println("✖ Config save:", err)
        os.Exit(1)
    }
    os.Chmod(*cfgPath, 0o600)

    fmt.Println("▶ Restarting service…")
    runCmd("systemctl", "daemon-reload")
    runCmd("systemctl", "restart", defService)

    fmt.Println()
    fmt.Println("╔══════════════════════════════════════════════╗")
    fmt.Println("║  SSL configured successfully                 ║")
    fmt.Println("╠══════════════════════════════════════════════╣")
    fmt.Printf("║  Panel:  https://%s\n", *domain)
    fmt.Printf("║  Cert:   %s\n", certFile)
    fmt.Println("║  Renewal: certbot renews automatically (systemd timer).")
    fmt.Println("║           After each renewal run:            ")
    fmt.Println("║             certbot renew --deploy-hook \"systemctl restart aquapanel\"")
    fmt.Println("╚══════════════════════════════════════════════╝")
}

func commandExists(name string) bool {
    _, err := exec.LookPath(name)
    return err == nil
}

// openDB opens the database using config at the given path (or default).
func openDB(cfgPath, dataDir string) (*gorm.DB, *config.Config, error) {
        if dataDir == "" {
                dataDir = defDataDir
        }
        if cfgPath == "" {
                cfgPath = defConfigPath
        }
        cfg, err := config.Load(cfgPath, dataDir)
        if err != nil {
                return nil, nil, fmt.Errorf("config load: %w", err)
        }
        db, err := database.Open(cfg.DatabasePath(), "warn")
        if err != nil {
                return nil, nil, fmt.Errorf("db open: %w", err)
        }
        return db, cfg, nil
}

// ---- install ----
func cmdInstall(args []string) {
        fs := flag.NewFlagSet("install", flag.ExitOnError)
        cfgPath := fs.String("config", defConfigPath, "config file path")
        dataDir := fs.String("data", defDataDir, "data directory")
        port := fs.Int("port", 5432, "panel listen port")
        fs.Parse(args)

        fmt.Printf("╔══════════════════════════════════════════╗\n")
        fmt.Printf("║   AquaPanel %s installer                     ║\n", version)
        fmt.Printf("╚══════════════════════════════════════════╝\n")

        if os.Geteuid() != 0 {
                fmt.Println("✖ Please run as root (use sudo).")
                os.Exit(1)
        }

        // 1. Self-binary location
        selfPath, err := os.Executable()
        if err != nil {
                fmt.Println("✖ Cannot determine binary path:", err)
                os.Exit(1)
        }
        selfPath, _ = filepath.EvalSymlinks(selfPath)

        // 2. Copy binary to /usr/local/bin
        fmt.Println("▶ Installing binary…")
        if selfPath != defBinPath {
                if err := copyFile(selfPath, defBinPath); err != nil {
                        fmt.Println("✖ Failed to install binary:", err)
                        os.Exit(1)
                }
                if err := os.Chmod(defBinPath, 0o755); err != nil {
                        fmt.Println("✖ chmod:", err)
                        os.Exit(1)
                }
        }
        fmt.Println("  ✓ Binary installed at", defBinPath)

        // 3. Create service user
        fmt.Println("▶ Creating service user: aquapanel")
        if !userExists("aquapanel") {
                cmd := exec.Command("useradd", "--system", "--no-create-home", "--shell", "/usr/sbin/nologin", "aquapanel")
                if err := cmd.Run(); err != nil {
                        fmt.Println("  (user creation warning:", err, ")")
                }
        }

        // 4. Directories
        fmt.Println("▶ Creating directories…")
        for _, d := range []string{
                *dataDir, *dataDir + "/db", *dataDir + "/xray", *dataDir + "/xray/assets",
                *dataDir + "/backups", filepath.Dir(*cfgPath), "/var/log/aquapanel",
        } {
                os.MkdirAll(d, 0o755)
        }

        // 5. Config
        if _, err := os.Stat(*cfgPath); os.IsNotExist(err) {
                fmt.Println("▶ Writing default config…")
                conf := fmt.Sprintf(`{
  "listen": "0.0.0.0:%d",
  "data_dir": "%s",
  "log_file": "/var/log/aquapanel/aquapanel.log",
  "log_level": "info",
  "xray_binary": "/usr/local/bin/xray",
  "xray_config": "%s/xray/config.json",
  "xray_assets": "%s/xray/assets",
  "sub_path": "/s",
  "panel_domain": "",
  "tls_enabled": false
}
`, *port, *dataDir, *dataDir, *dataDir)
                os.WriteFile(*cfgPath, []byte(conf), 0o600)
        } else {
                fmt.Println("▶ Config already exists, keeping it.")
        }

        // 6. systemd service
        fmt.Println("▶ Installing systemd service…")
        service := fmt.Sprintf(`[Unit]
Description=AquaPanel - Next-generation Xray Management
After=network.target nss-lookup.target
Wants=network-online.target

[Service]
Type=simple
User=aquapanel
Group=aquapanel
WorkingDirectory=%s
ExecStart=%s run -config %s -data %s
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
StandardOutput=append:/var/log/aquapanel/aquapanel-stdout.log
StandardError=append:/var/log/aquapanel/aquapanel-stderr.log

NoNewPrivileges=yes
ProtectSystem=full
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=%s /var/log/aquapanel

[Install]
WantedBy=multi-user.target
`, *dataDir, defBinPath, *cfgPath, *dataDir, *dataDir)
        os.WriteFile("/etc/systemd/system/aquapanel.service", []byte(service), 0o644)

        // 7. Permissions
        fmt.Println("▶ Setting permissions…")
        chownRecursive(*dataDir, "aquapanel")
        chownRecursive("/var/log/aquapanel", "aquapanel")

        // 8. Enable & start
        fmt.Println("▶ Enabling and starting service…")
        runCmd("systemctl", "daemon-reload")
        runCmd("systemctl", "enable", defService)
        runCmd("systemctl", "restart", defService)

        // 9. Firewall hint
        fmt.Println("▶ Firewall: sudo ufw allow", *port, "tcp")

        fmt.Println()
        fmt.Println("╔══════════════════════════════════════════════╗")
        fmt.Println("║  AquaPanel installation complete             ║")
        fmt.Println("╠══════════════════════════════════════════════╣")
        hostIP := hostIP()
        fmt.Printf("║  Panel:  http://%s:%d\n", hostIP, *port)
        fmt.Println("║  Default login: admin / admin (change immediately)")
        fmt.Println("║")
        fmt.Println("║  Service: systemctl {start|stop|restart|status} aquapanel")
        fmt.Printf("║  Config:  %s\n", *cfgPath)
        fmt.Printf("║  Data:    %s\n", *dataDir)
        fmt.Println("║  Logs:    /var/log/aquapanel")
        fmt.Println("╚══════════════════════════════════════════════╝")
}

// ---- uninstall ----
func cmdUninstall(args []string) {
        fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
        purge := fs.Bool("purge", false, "also remove all data, config, and database")
        dataDir := fs.String("data", defDataDir, "data directory (for --purge)")
        cfgPath := fs.String("config", defConfigPath, "config file path (for --purge)")
        fs.Parse(args)

        fmt.Printf("╔══════════════════════════════════════════╗\n")
        fmt.Printf("║   AquaPanel uninstaller                       ║\n")
        fmt.Printf("╚══════════════════════════════════════════╝\n")

        if os.Geteuid() != 0 {
                fmt.Println("✖ Please run as root (use sudo).")
                os.Exit(1)
        }

        fmt.Println("▶ Stopping service…")
        runCmd("systemctl", "stop", defService)

        fmt.Println("▶ Disabling service…")
        runCmd("systemctl", "disable", defService)

        fmt.Println("▶ Removing systemd unit…")
        os.Remove("/etc/systemd/system/aquapanel.service")
        runCmd("systemctl", "daemon-reload")

        fmt.Println("▶ Removing binary…")
        os.Remove(defBinPath)

        if *purge {
                fmt.Println("▶ --purge: removing data, config, and logs…")
                os.RemoveAll(*dataDir)
                os.RemoveAll(*cfgPath)
                os.RemoveAll("/var/log/aquapanel")
                os.RemoveAll("/etc/aquapanel")
                fmt.Println("  ✓ All AquaPanel data removed.")
        } else {
                fmt.Println("▶ Keeping data/config (use --purge to remove everything).")
        }

        fmt.Println()
        fmt.Println("╔══════════════════════════════════════════════╗")
        fmt.Println("║  AquaPanel uninstalled                        ║")
        fmt.Println("╚══════════════════════════════════════════════╝")
}

// ---- reset-password ----
func cmdResetPassword(args []string) {
        fs := flag.NewFlagSet("reset-password", flag.ExitOnError)
        cfgPath := fs.String("config", defConfigPath, "config file path")
        dataDir := fs.String("data", defDataDir, "data directory")
        username := fs.String("username", "", "new username (optional, keeps existing if blank)")
        password := fs.String("password", "", "new password (prompted if blank)")
        fs.Parse(args)

        fmt.Printf("╔══════════════════════════════════════════╗\n")
        fmt.Printf("║   AquaPanel password reset                   ║\n")
        fmt.Printf("╚══════════════════════════════════════════╝\n")

        db, cfg, err := openDB(*cfgPath, *dataDir)
        if err != nil {
                fmt.Println("✖ Cannot open database:", err)
                fmt.Println("  Make sure the config/data path is correct.")
                os.Exit(1)
        }
        _ = cfg

        reader := bufio.NewReader(os.Stdin)

        // Determine target admin
        var admin models.Admin
        var admins []models.Admin
        db.Order("id asc").Find(&admins)
        if len(admins) == 0 {
                fmt.Println("✖ No admin accounts found in the database.")
                fmt.Println("  Run the panel once to seed the default admin, then retry.")
                os.Exit(1)
        }
        if len(admins) == 1 {
                admin = admins[0]
                fmt.Printf("Resetting admin: %s\n", admin.Username)
        } else {
                fmt.Println("Multiple admins found. Select one:")
                for i, a := range admins {
                        fmt.Printf("  [%d] %s (role: %s)\n", i+1, a.Username, a.Role)
                }
                fmt.Print("Enter number: ")
                choice, _ := reader.ReadString('\n')
                choice = strings.TrimSpace(choice)
                var idx int
                fmt.Sscanf(choice, "%d", &idx)
                if idx < 1 || idx > len(admins) {
                        fmt.Println("✖ Invalid selection.")
                        os.Exit(1)
                }
                admin = admins[idx-1]
        }

        // Username
        if *username == "" {
                fmt.Print("New username (blank to keep '" + admin.Username + "'): ")
                line, _ := reader.ReadString('\n')
                line = strings.TrimSpace(line)
                if line != "" {
                        *username = line
                }
        }
        // Password
        if *password == "" {
                fmt.Print("New password (blank for auto-generated): ")
                pwBytes, err := readPassword()
                if err != nil {
                        fmt.Println("✖ Read error:", err)
                        os.Exit(1)
                }
                *password = strings.TrimSpace(string(pwBytes))
                fmt.Println()
                if *password == "" {
                        *password = randomToken(12)
                        fmt.Println("  Generated password:", *password)
                }
        }

        if len(*password) < 6 {
                fmt.Println("✖ Password too short (min 6 characters).")
                os.Exit(1)
        }

        hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
        if err != nil {
                fmt.Println("✖ Hash error:", err)
                os.Exit(1)
        }

        updates := map[string]interface{}{
                "password_hash":  string(hash),
                "totp_enabled":   false,
                "totp_secret":    "",
        }
        if *username != "" {
                // check uniqueness (ignore "record not found" — that's the good case)
                var count int64
                db.Model(&models.Admin{}).Where("username = ? AND id != ?", *username, admin.ID).Count(&count)
                if count > 0 {
                        fmt.Printf("✖ Username '%s' is already taken by another admin.\n", *username)
                        os.Exit(1)
                }
                updates["username"] = *username
        }

        if err := db.Model(&admin).Updates(updates).Error; err != nil {
                fmt.Println("✖ Update error:", err)
                os.Exit(1)
        }

        // Invalidate active sessions for this admin
        db.Where("admin_id = ?", admin.ID).Delete(&models.Session{})

        finalUser := admin.Username
        if *username != "" {
                finalUser = *username
        }

        fmt.Println()
        fmt.Println("╔══════════════════════════════════════════════╗")
        fmt.Println("║  Admin credentials reset successfully        ║")
        fmt.Println("╠══════════════════════════════════════════════╣")
        fmt.Printf("║  Username: %s\n", finalUser)
        fmt.Printf("║  Password: %s\n", *password)
        fmt.Println("║  2FA:      disabled (re-enable from settings)")
        fmt.Println("║")
        fmt.Println("║  Restart the service to apply: systemctl restart aquapanel")
        fmt.Println("╚══════════════════════════════════════════════╝")
}

// ---- status ----
func cmdStatus(args []string) {
        fmt.Printf("AquaPanel %s\n", version)
        fmt.Println()
        fmt.Println("=== Service status ===")
        out, err := exec.Command("systemctl", "status", defService, "--no-pager", "-l").CombinedOutput()
        if err != nil {
                fmt.Println("(service not installed or not running)")
                fmt.Println(string(out))
        } else {
                fmt.Println(string(out))
        }
        fmt.Println("=== Binary ===")
        if _, err := os.Stat(defBinPath); err == nil {
                fmt.Println("  installed:", defBinPath)
        } else {
                fmt.Println("  not installed at", defBinPath)
        }
}

// ---- helpers ----
func copyFile(src, dst string) error {
        data, err := os.ReadFile(src)
        if err != nil {
                return err
        }
        return os.WriteFile(dst, data, 0o755)
}

func userExists(name string) bool {
        out, err := exec.Command("id", name).CombinedOutput()
        return err == nil && len(out) > 0
}

func chownRecursive(path, user string) {
        uid, gid := resolveUIDGID(user)
        if uid < 0 {
                return
        }
        filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
                if err == nil {
                        os.Chown(p, uid, gid)
                }
                return nil
        })
}

func resolveUIDGID(user string) (int, int) {
        out, err := exec.Command("id", "-u", user).Output()
        if err != nil {
                return -1, -1
        }
        uid := parseInt(strings.TrimSpace(string(out)))
        out, err = exec.Command("id", "-g", user).Output()
        if err != nil {
                return uid, -1
        }
        gid := parseInt(strings.TrimSpace(string(out)))
        return uid, gid
}

func parseInt(s string) int {
        var n int
        fmt.Sscanf(s, "%d", &n)
        return n
}

func runCmd(name string, args ...string) {
        cmd := exec.Command(name, args...)
        cmd.Stdout = os.Stdout
        cmd.Stderr = os.Stderr
        _ = cmd.Run()
}

func hostIP() string {
        out, err := exec.Command("hostname", "-I").Output()
        if err != nil {
                return "localhost"
        }
        ip := strings.Fields(string(out))
        if len(ip) > 0 {
                return ip[0]
        }
        return "localhost"
}

func readPassword() ([]byte, error) {
        // Use golang.org/x/term for cross-platform password input with echo off.
        fd := int(os.Stdin.Fd())
        if !term.IsTerminal(fd) {
                // fallback: plain read (no echo control available)
                return readLineBytes()
        }
        return term.ReadPassword(fd)
}

func readLineBytes() ([]byte, error) {
        var buf []byte
        for {
                b := make([]byte, 1)
                n, err := os.Stdin.Read(b)
                if err != nil || n == 0 {
                        return buf, err
                }
                if b[0] == '\n' {
                        return buf, nil
                }
                buf = append(buf, b[0])
        }
}

func randomToken(n int) string {
        const chars = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
        f, err := os.Open("/dev/urandom")
        if err != nil {
                return "changeme123"
        }
        defer f.Close()
        buf := make([]byte, n)
        f.Read(buf)
        out := make([]byte, n)
        for i, b := range buf {
                out[i] = chars[int(b)%len(chars)]
        }
        return string(out)
}
