package xray

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/aquapanel/aquapanel/internal/config"
	"github.com/aquapanel/aquapanel/internal/logger"
	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/shirou/gopsutil/v3/process"
	"gorm.io/gorm"
)

type Manager struct {
	cfg    *config.Config
	log    *logger.Logger
	db     *gorm.DB
	mu     sync.Mutex
	cmd    *exec.Cmd
	pid    int
	state  string // stopped, running, error
	logBuf *ringBuffer
	startedAt time.Time
}

func NewManager(cfg *config.Config, log *logger.Logger) *Manager {
	m := &Manager{cfg: cfg, log: log, state: "stopped", logBuf: newRingBuffer(2000)}
	return m
}

func (m *Manager) DB() *gorm.DB { return m.db }

// AttachDB attaches the database after init
func (m *Manager) AttachDB(db *gorm.DB) { m.db = db }

// State returns current state and PID
func (m *Manager) State() (state string, pid int, startedAt time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != nil && m.cmd.Process != nil {
		// verify still alive
		if !processAlive(m.cmd.Process.Pid) {
			m.state = "stopped"
			m.pid = 0
		}
	}
	return m.state, m.pid, m.startedAt
}

func (m *Manager) Logs() string {
	return m.logBuf.String()
}

// Start spawns the xray process with current config.
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != nil && m.cmd.Process != nil && processAlive(m.cmd.Process.Pid) {
		return errors.New("xray already running")
	}
	binary := m.cfg.XrayBinary
	if binary == "" {
		binary = "/usr/local/bin/xray"
	}
	if _, err := os.Stat(binary); err != nil {
		// try PATH lookup
		if p, e := exec.LookPath("xray"); e == nil {
			binary = p
		} else {
			return fmt.Errorf("xray binary not found: %s", binary)
		}
	}
	if err := os.MkdirAll(filepath.Dir(m.cfg.XrayConfig), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(m.cfg.XrayAssets, 0o755); err != nil {
		return err
	}
	cmd := exec.Command(binary, "run", "-c", m.cfg.XrayConfig)
	cmd.Env = append(os.Environ(), "XRAY_LOCATION_ASSET="+m.cfg.XrayAssets)
	cmd.Stdout = &logWriter{m: m, level: "info"}
	cmd.Stderr = &logWriter{m: m, level: "error"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		m.state = "error"
		return err
	}
	m.cmd = cmd
	m.pid = cmd.Process.Pid
	m.state = "running"
	m.startedAt = time.Now()
	m.log.Infof("xray started pid=%d", m.pid)
	// don't wait — but watch in background
	go func() {
		_ = cmd.Wait()
		m.mu.Lock()
		if m.cmd == cmd {
			m.state = "stopped"
			m.pid = 0
		}
		m.mu.Unlock()
		m.log.Infof("xray process exited")
	}()
	return nil
}

// Stop terminates the xray process gracefully.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == nil || m.cmd.Process == nil {
		m.state = "stopped"
		return nil
	}
	pid := m.cmd.Process.Pid
	if !processAlive(pid) {
		m.cmd = nil
		m.pid = 0
		m.state = "stopped"
		return nil
	}
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	time.Sleep(500 * time.Millisecond)
	if processAlive(pid) {
		_ = syscall.Kill(-pid, syscall.SIGKILL)
	}
	m.cmd = nil
	m.pid = 0
	m.state = "stopped"
	m.log.Infof("xray stopped")
	return nil
}

// Restart stops then starts
func (m *Manager) Restart() error {
	_ = m.Stop()
	time.Sleep(300 * time.Millisecond)
	return m.Start()
}

// ApplyConfig writes the config to disk and restarts if running.
func (m *Manager) ApplyConfig(cfg *Config) error {
	data, err := cfg.Marshal()
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config invalid: %w", err)
	}
	if err := os.WriteFile(m.cfg.XrayConfig, data, 0o600); err != nil {
		return err
	}
	m.mu.Lock()
	running := m.state == "running" && m.cmd != nil && m.cmd.Process != nil
	m.mu.Unlock()
	if running {
		return m.Restart()
	}
	return nil
}

// ValidateConfig runs xray -test -c on the current config.
func (m *Manager) ValidateConfig() error {
	binary := m.cfg.XrayBinary
	if _, err := exec.LookPath(binary); err != nil {
		if p, e := exec.LookPath("xray"); e == nil {
			binary = p
		} else {
			return errors.New("xray binary not found")
		}
	}
	out, err := exec.Command(binary, "-test", "-c", m.cfg.XrayConfig).CombinedOutput()
	if err != nil {
		return fmt.Errorf("validation failed: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// GenerateConfig builds and writes the config from the DB.
func (m *Manager) GenerateConfig(serverName string) error {
	if m.db == nil {
		return errors.New("db not attached")
	}
	var inbounds []models.Inbound
	if err := m.db.Find(&inbounds).Error; err != nil {
		return err
	}
	// load nested
	for i := range inbounds {
		m.loadNested(&inbounds[i])
	}
	clientsByInbound := map[uint][]models.Client{}
	for _, in := range inbounds {
		var clients []models.Client
		m.db.Where("inbound_id = ?", in.ID).Find(&clients)
		clientsByInbound[in.ID] = clients
	}
	// load outbounds
	var outbounds []models.Outbound
	if err := m.db.Where("enable = ?", true).Find(&outbounds).Error; err != nil {
		return err
	}
	// load routing rules
	var routingRules []models.RoutingRule
	if err := m.db.Where("enable = ?", true).Order("priority asc, id asc").Find(&routingRules).Error; err != nil {
		return err
	}
	apiPort := 10085
	if v, err := strconv.Atoi(getSetting(m.db, "xray.api_port")); err == nil {
		apiPort = v
	}
	apiTag := getSetting(m.db, "xray.api_inbound_tag")
	if apiTag == "" {
		apiTag = "api"
	}
	logLevel := getSetting(m.db, "xray.log_level")
	if logLevel == "" {
		logLevel = "warning"
	}
	cfg, err := GenerateFullConfig(inbounds, clientsByInbound, serverName, apiPort, apiTag, logLevel, outbounds, routingRules)
	if err != nil {
		return err
	}
	return m.ApplyConfig(cfg)
}

// loadNested loads TLS/Reality/Transport/Sniffing/Allocate for an inbound
func (m *Manager) loadNested(in *models.Inbound) {
	m.db.Where("inbound_id = ?", in.ID).First(&in.TLS)
	m.db.Where("inbound_id = ?", in.ID).First(&in.Reality)
	m.db.Where("inbound_id = ?", in.ID).First(&in.Transport)
	m.db.Where("inbound_id = ?", in.ID).First(&in.Sniffing)
	m.db.Where("inbound_id = ?", in.ID).First(&in.Allocate)
}

// Status returns full status for the API
func (m *Manager) Status() map[string]any {
	state, pid, started := m.State()
	uptime := time.Duration(0)
	if state == "running" {
		uptime = time.Since(started)
	}
	return map[string]any{
		"state":     state,
		"pid":       pid,
		"uptime_s":  int(uptime.Seconds()),
		"binary":    m.cfg.XrayBinary,
		"config":    m.cfg.XrayConfig,
	}
}

// Stop the manager (called on shutdown)
func (m *Manager) StopAll() {
	_ = m.Stop()
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return false
	}
	_, err = p.Status()
	return err == nil
}

// settings helper
func getSetting(db *gorm.DB, key string) string {
	var s models.Setting
	if err := db.Where("`key` = ?", key).First(&s).Error; err != nil {
		return ""
	}
	return s.Value
}

// ----- ring buffer for logs -----
type ringBuffer struct {
	mu    sync.Mutex
	lines []string
	size  int
	idx   int
}

func newRingBuffer(size int) *ringBuffer {
	return &ringBuffer{size: size, lines: make([]string, 0, size)}
}

func (r *ringBuffer) Write(line string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lines) >= r.size {
		r.lines = r.lines[1:]
	}
	r.lines = append(r.lines, line)
}

func (r *ringBuffer) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.lines, "")
}

type logWriter struct {
	m     *Manager
	level string
}

func (w *logWriter) Write(p []byte) (int, error) {
	line := string(p)
	w.m.logBuf.Write(line)
	if w.level == "error" {
		w.m.log.Errorf("xray: %s", strings.TrimSpace(line))
	} else {
		w.m.log.Debugf("xray: %s", strings.TrimSpace(line))
	}
	return len(p), nil
}

// Watch for health: if state is "running" but process died, mark stopped.
func (m *Manager) WatchHealth(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.mu.Lock()
			if m.cmd != nil && m.cmd.Process != nil && !processAlive(m.cmd.Process.Pid) {
				m.state = "stopped"
				m.pid = 0
			}
			m.mu.Unlock()
		}
	}
}
