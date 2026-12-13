package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

type Logger struct {
	mu     sync.Mutex
	file   *os.File
	level  Level
	stderr *log.Logger
}

func New(path, level string) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log: %w", err)
	}
	l := &Logger{
		file:   f,
		level:  parseLevel(level),
		stderr: log.New(os.Stderr, "", log.LstdFlags),
	}
	return l, nil
}

func parseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func (l *Logger) log(level Level, prefix, format string, args ...any) {
	if level < l.level {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("%s [%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), prefix, msg)
	if l.file != nil {
		_, _ = l.file.WriteString(line)
	}
	l.stderr.Print(line)
}

func (l *Logger) Debugf(f string, a ...any) { l.log(LevelDebug, "DEBUG", f, a...) }
func (l *Logger) Infof(f string, a ...any)  { l.log(LevelInfo, "INFO", f, a...) }
func (l *Logger) Warnf(f string, a ...any)  { l.log(LevelWarn, "WARN", f, a...) }
func (l *Logger) Errorf(f string, a ...any) { l.log(LevelError, "ERROR", f, a...) }
func (l *Logger) Fatalf(f string, a ...any) {
	l.log(LevelError, "FATAL", f, a...)
	os.Exit(1)
}

func (l *Logger) Writer() io.Writer { return l.file }
