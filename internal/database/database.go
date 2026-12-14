package database

import (
        "fmt"
        "log"
        "os"
        "path/filepath"
        "strings"

        "github.com/glebarez/sqlite" // pure-Go SQLite driver: static CGO_ENABLED=0 builds work
        "gorm.io/driver/postgres"
        "gorm.io/gorm"
        gormlogger "gorm.io/gorm/logger"
)

func Open(dsn, level string) (*gorm.DB, error) {
        gormLevel := gormlogger.Warn
        switch strings.ToLower(level) {
        case "debug":
                gormLevel = gormlogger.Info
        case "error":
                gormLevel = gormlogger.Error
        case "silent":
                gormLevel = gormlogger.Silent
        }
        cfg := &gorm.Config{
                Logger: gormlogger.Default.LogMode(gormLevel),
        }
        var db *gorm.DB
        var err error
        if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") || strings.HasPrefix(dsn, "host=") {
                db, err = gorm.Open(postgres.Open(dsn), cfg)
        } else {
                // SQLite path
                if err := os.MkdirAll(filepath.Dir(dsn), 0o755); err != nil {
                        return nil, err
                }
                dsn = dsn + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(on)"
                db, err = gorm.Open(sqlite.Open(dsn), cfg)
        }
        if err != nil {
                return nil, fmt.Errorf("open db: %w", err)
        }
        sqlDB, err := db.DB()
        if err != nil {
                return nil, err
        }
        sqlDB.SetMaxIdleConns(5)
        sqlDB.SetMaxOpenConns(50)
        log.Println("database connection established")
        return db, nil
}
