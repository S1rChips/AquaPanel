package main

import (
        "context"
        "flag"
        "fmt"
        "log"
        "os"
        "os/signal"
        "syscall"
        "time"

        "github.com/aquapanel/aquapanel/internal/api"
        "github.com/aquapanel/aquapanel/internal/config"
        "github.com/aquapanel/aquapanel/internal/database"
        "github.com/aquapanel/aquapanel/internal/logger"
        "github.com/aquapanel/aquapanel/internal/migrations"
        "github.com/aquapanel/aquapanel/internal/subscription"
        "github.com/aquapanel/aquapanel/internal/worker"
        "github.com/aquapanel/aquapanel/internal/xray"
        "github.com/aquapanel/aquapanel/web"
)

var (
        version = "1.0.5"
        commit  = "none"
        date    = "unknown"
)

// Default paths
const (
        defConfigPath = "/etc/aquapanel/aquapanel.conf"
        defDataDir    = "/var/lib/aquapanel"
        defBinPath    = "/usr/local/bin/aquapanel"
        defService    = "aquapanel"
)

func main() {
        // Subcommand dispatch: aquapanel <command> [flags]
        args := os.Args
        if len(args) > 1 {
                switch args[1] {
                case "run", "serve", "start":
                        runServer(args[2:])
                        return
                case "install":
                        cmdInstall(args[2:])
                        return
                case "uninstall", "remove":
                        cmdUninstall(args[2:])
                        return
                case "update":
                        cmdUpdate(args[2:])
                        return
                case "reset-password":
                        cmdResetPassword(args[2:])
                        return
                case "ssl", "cert":
                        cmdSSL(args[2:])
                        return
                case "version", "-v", "--version":
                        fmt.Printf("AquaPanel %s (commit %s, built %s)\n", version, commit, date)
                        return
                case "status":
                        cmdStatus(args[2:])
                        return
                case "help", "-h", "--help":
                        printHelp()
                        return
                }
        }
        // No subcommand: default to running the server (backward compatible)
        runServer(args[1:])
}

func printHelp() {
        fmt.Printf(`AquaPanel %s — Next-generation Xray management

Usage:
  aquapanel [command] [flags]

Commands:
  run, serve            Run the panel server (default)
  install               Install AquaPanel as a system service
  uninstall             Remove AquaPanel service and (optionally) all data
  update                Check for and install updates from GitHub releases
  ssl                   Issue a Let's Encrypt certificate and enable HTTPS
  reset-password        Reset admin username and password
  status                Show service status
  version               Print version info
  help                  Show this help

Default server flags:
  -config string   config file path (default %s)
  -data string     data directory (default %s)
  -listen string   override listen address

Examples:
  sudo aquapanel install
  sudo aquapanel update
  sudo aquapanel update --check
  sudo aquapanel ssl -domain panel.example.com -email you@example.com
  sudo aquapanel reset-password
  sudo aquapanel uninstall --purge
  aquapanel run -config /etc/aquapanel/aquapanel.conf

`, version, defConfigPath, defDataDir)
}

// runServer runs the HTTP panel server (the original main() logic).
func runServer(args []string) {
        fs := flag.NewFlagSet("run", flag.ExitOnError)
        cfgPath := fs.String("config", defConfigPath, "config file path")
        dataDir := fs.String("data", defDataDir, "data directory")
        listen := fs.String("listen", "", "override listen address")
        printVersion := fs.Bool("version", false, "print version and exit")
        fs.Parse(args)

        if *printVersion {
                fmt.Printf("AquaPanel %s (commit %s, built %s)\n", version, commit, date)
                return
        }

        cfg, err := config.Load(*cfgPath, *dataDir)
        if err != nil {
                log.Fatalf("config load: %v", err)
        }
        if *listen != "" {
                cfg.Listen = *listen
        }

        logr, err := logger.New(cfg.LogFile, cfg.LogLevel)
        if err != nil {
                log.Fatalf("logger: %v", err)
        }
        defer logr.Close()
        logr.Infof("AquaPanel %s starting (data=%s, listen=%s)", version, cfg.DataDir, cfg.Listen)

        db, err := database.Open(cfg.DatabasePath(), cfg.LogLevel)
        if err != nil {
                logr.Fatalf("db open: %v", err)
        }
        if err := migrations.Run(db); err != nil {
                logr.Fatalf("migrations: %v", err)
        }
        migrations.SeedIfEmpty(db)

        xrayMgr := xray.NewManager(cfg, logr)
        subSvc := subscription.NewService(db, cfg)
        worker.RunBackground(db, cfg, logr, xrayMgr, subSvc)

        // Embedded frontend
        webRoot, err := web.HTTPFS()
        if err != nil {
                logr.Fatalf("web fs: %v", err)
        }

        srv := api.NewServer(cfg, db, logr, xrayMgr, subSvc, webRoot, version)
        go func() {
                if err := srv.Start(); err != nil {
                        logr.Fatalf("server: %v", err)
                }
        }()

        // Stop signal handling
        stop := make(chan os.Signal, 1)
        signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
        <-stop
        logr.Infof("shutdown signal received")
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()
        _ = srv.Stop(ctx)
        xrayMgr.Stop()
        logr.Infof("bye")
}

