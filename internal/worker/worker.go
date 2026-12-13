package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/aquapanel/aquapanel/internal/config"
	"github.com/aquapanel/aquapanel/internal/logger"
	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/aquapanel/aquapanel/internal/subscription"
	"github.com/aquapanel/aquapanel/internal/xray"
	"gorm.io/gorm"
)

func RunBackground(db *gorm.DB, cfg *config.Config, log *logger.Logger, xrayMgr *xray.Manager, subSvc *subscription.Service) {
	ctx, cancel := context.WithCancel(context.Background())
	_ = cancel
	xrayMgr.AttachDB(db)
	go xrayMgr.WatchHealth(ctx)
	go expireWorker(ctx, db, log)
	go trafficWorker(ctx, db, log)
	go backupWorker(ctx, db, cfg, log)
	go statsPruneWorker(ctx, db, log)
	// Auto-install Xray if missing, then generate config & start
	go func() {
		if !xray.IsInstalled(cfg.XrayBinary) {
			log.Infof("xray binary not found — auto-installing…")
			if path, err := xray.EnsureInstalled(cfg.XrayBinary); err != nil {
				log.Warnf("xray auto-install failed (will retry on demand): %v", err)
				return
			} else {
				log.Infof("xray installed at %s — version: %s", path, xray.Version(path))
				cfg.XrayBinary = path
				go func() {
					if err := xray.DownloadGeoFiles(cfg.XrayAssets); err != nil {
						log.Debugf("geo files download: %v", err)
					}
				}()
			}
		} else {
			log.Infof("xray ready (%s)", xray.Version(cfg.XrayBinary))
			go func() {
				if err := xray.DownloadGeoFiles(cfg.XrayAssets); err != nil {
					log.Debugf("geo files download: %v", err)
				}
			}()
		}
		if err := xrayMgr.GenerateConfig(cfg.PanelDomain); err != nil {
			log.Warnf("initial xray config: %v", err)
			return
		}
		if err := xrayMgr.Start(); err != nil {
			log.Debugf("xray not started: %v", err)
		}
	}()
	_ = subSvc
}

func expireWorker(ctx context.Context, db *gorm.DB, log *logger.Logger) {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := time.Now()
			// Expire by date
			res := db.Model(&models.Client{}).
				Where("enable = ? AND expiry_time IS NOT NULL AND expiry_time < ?", true, now).
				Update("enable", false)
			if res.Error != nil {
				log.Warnf("expire worker date: %v", res.Error)
			}
			// Expire by traffic
			var clients []models.Client
			db.Where("enable = ? AND total_gb > 0", true).Find(&clients)
			for _, c := range clients {
				if c.Up+c.Down >= c.TotalGB {
					db.Model(&models.Client{}).Where("id = ?", c.ID).Update("enable", false)
				}
			}
		}
	}
}

func trafficWorker(ctx context.Context, db *gorm.DB, log *logger.Logger) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			var inbounds []models.Inbound
			db.Find(&inbounds)
			// In a real panel we'd query Xray's stats API; for the standalone panel we
			// record periodic snapshots of stored traffic so charts have data.
			for _, in := range inbounds {
				stamp := time.Now()
				stat := models.TrafficStat{ClientID: 0, Up: in.Up, Down: in.Down, Stamp: stamp}
				_ = db.Create(&stat).Error
			}
		}
	}
}

func statsPruneWorker(ctx context.Context, db *gorm.DB, log *logger.Logger) {
	t := time.NewTicker(1 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			cutoff := time.Now().AddDate(0, 0, -30)
			db.Where("stamp < ?", cutoff).Delete(&models.TrafficStat{})
		}
	}
}

func backupWorker(ctx context.Context, db *gorm.DB, cfg *config.Config, log *logger.Logger) {
	t := time.NewTicker(1 * time.Hour)
	defer t.Stop()
	run := func() {
		var enabled bool
		if v := getSetting(db, "backup.auto"); v == "true" {
			enabled = true
		}
		if !enabled {
			return
		}
		interval := 24
		if v := getSetting(db, "backup.interval_hours"); v != "" {
			fmt.Sscanf(v, "%d", &interval)
		}
		// simple: every run, take a backup (rate-limited by interval via timestamp check)
		var last models.Backup
		if err := db.Where("auto = ?", true).Order("created_at desc").First(&last).Error; err == nil {
			if time.Since(last.CreatedAt) < time.Duration(interval)*time.Hour {
				return
			}
		}
		backupPath := filepath.Join(cfg.DataDir, "backups", fmt.Sprintf("auto-%s.db", time.Now().Format("20060102-150405")))
		if err := backupSQLite(db, cfg, backupPath); err != nil {
			log.Warnf("backup worker: %v", err)
			return
		}
		log.Infof("auto backup created: %s", backupPath)
		keep := 7
		fmt.Sscanf(getSetting(db, "backup.keep"), "%d", &keep)
		if keep > 0 {
			var old []models.Backup
			db.Where("auto = ?", true).Order("created_at desc").Offset(keep).Limit(100).Find(&old)
			for _, o := range old {
				_ = removeFile(o.Path)
				db.Delete(&o)
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}

func backupSQLite(db *gorm.DB, cfg *config.Config, dest string) error {
	src := cfg.DatabasePath()
	if src == "" {
		return fmt.Errorf("no db path")
	}
	data, err := readAll(src)
	if err != nil {
		return err
	}
	if err := writeFile(dest, data); err != nil {
		return err
	}
	b := models.Backup{Path: dest, Size: int64(len(data)), Type: "db", Auto: true}
	return db.Create(&b).Error
}

func getSetting(db *gorm.DB, key string) string {
	var s models.Setting
	if err := db.Where("`key` = ?", key).First(&s).Error; err != nil {
		return ""
	}
	return s.Value
}
