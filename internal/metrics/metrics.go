package metrics

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]bool
	stopCh  chan struct{}
	started atomic.Bool
}

func NewHub() *Hub {
	return &Hub{clients: map[*websocket.Conn]bool{}, stopCh: make(chan struct{})}
}

func (h *Hub) Register(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

func (h *Hub) Unregister(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	_ = c.Close()
}

func (h *Hub) Start() {
	if !h.started.CompareAndSwap(false, true) {
		return
	}
	go h.loop()
}

func (h *Hub) loop() {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	var prevNetSent, prevNetRecv uint64
	prevNetSent, prevNetRecv = 0, 0
	prevTime := time.Now()
	for {
		select {
		case <-h.stopCh:
			return
		case <-t.C:
			snap := TakeSnapshot()
			// compute network rate
			curSent := snap.NetTotalSent
			curRecv := snap.NetTotalRecv
			elapsed := time.Since(prevTime).Seconds()
			if prevNetSent > 0 && elapsed > 0 {
				snap.NetSentRate = float64(curSent-prevNetSent) / elapsed
				snap.NetRecvRate = float64(curRecv-prevNetRecv) / elapsed
			}
			prevNetSent = curSent
			prevNetRecv = curRecv
			prevTime = time.Now()
			h.broadcast(snap)
		}
	}
}

func (h *Hub) broadcast(s Snapshot) {
	h.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(h.clients))
	for c := range h.clients {
		conns = append(conns, c)
	}
	h.mu.Unlock()
	for _, c := range conns {
		_ = c.WriteJSON(s)
	}
}

// Snapshot is the realtime metrics payload.
type Snapshot struct {
	TS           time.Time `json:"ts"`
	CPU          float64   `json:"cpu"`
	CPUPerCore   []float64 `json:"cpu_per_core"`
	MemUsed      uint64    `json:"mem_used"`
	MemTotal     uint64    `json:"mem_total"`
	SwapUsed     uint64    `json:"swap_used"`
	SwapTotal    uint64    `json:"swap_total"`
	DiskUsed     uint64    `json:"disk_used"`
	DiskTotal    uint64    `json:"disk_total"`
	NetSentRate  float64   `json:"net_sent_rate"`
	NetRecvRate  float64   `json:"net_recv_rate"`
	NetTotalSent uint64    `json:"net_total_sent"`
	NetTotalRecv uint64    `json:"net_total_recv"`
	Load1        float64   `json:"load1"`
	Load5        float64   `json:"load5"`
	Load15       float64   `json:"load15"`
	Uptime       uint64    `json:"uptime"`
	Host         string    `json:"host"`
	OS           string    `json:"os"`
	CoreCount    int       `json:"core_count"`
}

func TakeSnapshot() Snapshot {
	s := Snapshot{TS: time.Now()}
	if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
		s.CPU = p[0]
	}
	if cores, err := cpu.Percent(0, true); err == nil {
		s.CPUPerCore = cores
		s.CoreCount = len(cores)
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		s.MemUsed = vm.Used
		s.MemTotal = vm.Total
	}
	if sm, err := mem.SwapMemory(); err == nil {
		s.SwapUsed = sm.Used
		s.SwapTotal = sm.Total
	}
	if d, err := disk.Usage("/"); err == nil {
		s.DiskUsed = d.Used
		s.DiskTotal = d.Total
	}
	if io, err := net.IOCounters(false); err == nil && len(io) > 0 {
		s.NetTotalSent = io[0].BytesSent
		s.NetTotalRecv = io[0].BytesRecv
	}
	if l, err := load.Avg(); err == nil {
		s.Load1 = l.Load1
		s.Load5 = l.Load5
		s.Load15 = l.Load15
	}
	if h, err := host.Info(); err == nil {
		s.Host = h.Hostname
		s.OS = h.Platform + " " + h.PlatformVersion
		s.Uptime = h.Uptime
	}
	return s
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// UpgradeWS upgrades HTTP to WebSocket for a hub.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	h.Register(c)
	go func() {
		defer h.Unregister(c)
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				return
			}
		}
	}()
}
