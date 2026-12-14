package xray

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Config represents an Xray-core configuration document.
type Config struct {
	Log             *LogConfig               `json:"log,omitempty"`
	API             *APIConfig               `json:"api,omitempty"`
	Inbounds        []InboundConfig          `json:"inbounds"`
	Outbounds       []OutboundConfig         `json:"outbounds"`
	Routing         *RoutingConfig           `json:"routing,omitempty"`
	Policy          *PolicyConfig            `json:"policy,omitempty"`
	Transport       map[string]any           `json:"transport,omitempty"`
	Stats           *StatsConfig             `json:"stats,omitempty"`
	Reverse         map[string]any           `json:"reverse,omitempty"`
	Fakedns         []map[string]any         `json:"fakedns,omitempty"`
	Observatory     *ObservatoryConfig       `json:"observatory,omitempty"`
	BurstObservatory *BurstObservatoryConfig `json:"burstObservatory,omitempty"`
}

type LogConfig struct {
	Access      string `json:"access,omitempty"`
	Error       string `json:"error,omitempty"`
	LogLevel    string `json:"loglevel"`
	DNSLogLevel string `json:"dnsLoglevel,omitempty"`
}

type APIConfig struct {
	Tag      string   `json:"tag"`
	Services []string `json:"services"`
}

type StatsConfig struct{}

type ObservatoryConfig struct {
	Tag          string `json:"tag"`
	Subject      []string `json:"subject"`
	ProbeInterval string `json:"probeInterval"`
	ProbeURL     string `json:"probeUrl"`
}

type BurstObservatoryConfig struct {
	Tag          string `json:"tag"`
	Subject      []string `json:"subject"`
	Interval     string `json:"interval"`
	BurstConfig  map[string]any `json:"burstConfig,omitempty"`
}

type InboundConfig struct {
	Tag            string            `json:"tag"`
	Port           any               `json:"port"`
	Listen         string            `json:"listen,omitempty"`
	Protocol       string            `json:"protocol"`
	Settings       map[string]any    `json:"settings"`
	StreamSettings *StreamSettings   `json:"streamSettings,omitempty"`
	Sniffing       map[string]any    `json:"sniffing,omitempty"`
	Allocate       map[string]any    `json:"allocate,omitempty"`
}

type StreamSettings struct {
	Network        string         `json:"network"`
	Security       string         `json:"security"`
	TLSSettings    *TLSSettings   `json:"tlsSettings,omitempty"`
	RealitySettings *RealitySettings `json:"realitySettings,omitempty"`
	WSSettings     *WSSettings    `json:"wsSettings,omitempty"`
	GRPCSettings   *GRPCSettings  `json:"grpcSettings,omitempty"`
	HTTPUPGSettings *HTTPUPGSettings `json:"httpupgradeSettings,omitempty"`
	XHTTPSettings  *XHTTPSettings `json:"splithttpSettings,omitempty"`
	Sockopt        *Sockopt       `json:"sockopt,omitempty"`
}

type TLSSettings struct {
	ServerName    string        `json:"serverName,omitempty"`
	MinVersion    string        `json:"minVersion,omitempty"`
	MaxVersion    string        `json:"maxVersion,omitempty"`
	Certificates  []CertEntry   `json:"certificates,omitempty"`
	ALPN          []string      `json:"alpn,omitempty"`
	CipherSuites  []string      `json:"cipherSuites,omitempty"`
	RejectUnknownSNI bool       `json:"rejectUnknownSNI,omitempty"`
}

type CertEntry struct {
	CertificateFile string `json:"certificateFile,omitempty"`
	KeyFile         string `json:"keyFile,omitempty"`
}

type RealitySettings struct {
	Show        bool     `json:"show"`
	Dest        string   `json:"dest"`
	Xver        int      `json:"xver"`
	ServerNames []string `json:"serverNames"`
	PrivateKey  string   `json:"privateKey"`
	ShortIds    []string `json:"shortIds"`
	SpiderX     string   `json:"spiderX,omitempty"`
}

type WSSettings struct {
	Path    string            `json:"path"`
	Host    string            `json:"host,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type GRPCSettings struct {
	ServiceName string `json:"serviceName"`
	MultiMode   bool   `json:"multiMode,omitempty"`
}

type HTTPUPGSettings struct {
	Path string `json:"path"`
	Host string `json:"host,omitempty"`
}

type XHTTPSettings struct {
	Path        string `json:"path"`
	Host        string `json:"host,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

type Sockopt struct {
	TCPFastOpen bool `json:"tcpFastOpen,omitempty"`
	TCPNoDelay  bool `json:"tcpNoDelay,omitempty"`
}

type OutboundConfig struct {
	Tag            string          `json:"tag"`
	Protocol       string          `json:"protocol"`
	Settings       map[string]any  `json:"settings"`
	StreamSettings *StreamSettings `json:"streamSettings,omitempty"`
}

type RoutingConfig struct {
	DomainStrategy string         `json:"domainStrategy,omitempty"`
	Rules          []RoutingRule  `json:"rules"`
}

type RoutingRule struct {
	Type        string   `json:"type,omitempty"`
	InboundTag  []string `json:"inboundTag,omitempty"`
	OutboundTag string   `json:"outboundTag,omitempty"`
	Domain      []string `json:"domain,omitempty"`
	IP          []string `json:"ip,omitempty"`
	Port        string   `json:"port,omitempty"`
	Protocol    []string `json:"protocol,omitempty"`
	Network     string   `json:"network,omitempty"`
	SourceIP    []string `json:"sourceIP,omitempty"`
	SourcePort  []string `json:"sourcePort,omitempty"`
}

type PolicyConfig struct {
	Levels map[int]PolicyLevel `json:"levels,omitempty"`
	System *PolicySystem       `json:"system,omitempty"`
}

type PolicyLevel struct {
	StatsUserUplink   bool `json:"statsUserUplink,omitempty"`
	StatsUserDownlink bool `json:"statsUserDownlink,omitempty"`
	Handshake         int  `json:"handshake,omitempty"`
}

type PolicySystem struct {
	StatsInboundUplink   bool `json:"statsInboundUplink,omitempty"`
	StatsInboundDownlink bool `json:"statsInboundDownlink,omitempty"`
	StatsOutboundUplink  bool `json:"statsOutboundUplink,omitempty"`
	StatsOutboundDownlink bool `json:"statsOutboundDownlink,omitempty"`
}

// NewBaseConfig returns a minimal valid Xray config with API inbound and a freedom outbound.
func NewBaseConfig(apiPort int, apiTag, logLevel string) *Config {
	if logLevel == "" {
		logLevel = "warning"
	}
	return &Config{
		Log: &LogConfig{LogLevel: logLevel},
		API: &APIConfig{Tag: apiTag, Services: []string{"HandlerService", "LoggerService", "StatsService"}},
		Stats: &StatsConfig{},
		Inbounds: []InboundConfig{
			{
				Tag:      apiTag,
				Listen:   "127.0.0.1",
				Port:     apiPort,
				Protocol: "dokodemo-door",
				Settings: map[string]any{"address": "127.0.0.1"},
			},
		},
		Outbounds: []OutboundConfig{
			{Tag: "direct", Protocol: "freedom", Settings: map[string]any{}},
			{Tag: "block", Protocol: "blackhole", Settings: map[string]any{}},
		},
		Routing: &RoutingConfig{
			DomainStrategy: "AsIs",
			Rules: []RoutingRule{
				{Type: "field", InboundTag: []string{apiTag}, OutboundTag: "api"},
				{Type: "field", IP: []string{"geoip:private"}, OutboundTag: "direct"},
			},
		},
		Policy: &PolicyConfig{
			Levels: map[int]PolicyLevel{0: {StatsUserUplink: true, StatsUserDownlink: true, Handshake: 4}},
			System: &PolicySystem{StatsInboundUplink: true, StatsInboundDownlink: true, StatsOutboundUplink: true, StatsOutboundDownlink: true},
		},
	}
}

// Marshal returns pretty JSON suitable for xray-core.
func (c *Config) Marshal() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// Validate returns an error if the config has obvious structural issues.
func (c *Config) Validate() error {
	if len(c.Inbounds) == 0 {
		return fmt.Errorf("config has no inbounds")
	}
	seen := map[int]bool{}
	for i, in := range c.Inbounds {
		if in.Protocol == "" {
			return fmt.Errorf("inbound %d missing protocol", i)
		}
		if !supportedProtocol(in.Protocol) {
			return fmt.Errorf("inbound %d unsupported protocol %q", i, in.Protocol)
		}
		if in.StreamSettings != nil {
			if err := validateStream(in.Protocol, in.StreamSettings); err != nil {
				return fmt.Errorf("inbound %d (%s): %w", i, in.Protocol, err)
			}
		}
		// port collision
		var p int
		switch v := in.Port.(type) {
		case float64:
			p = int(v)
		case int:
			p = v
		}
		if p > 0 {
			if seen[p] {
				return fmt.Errorf("inbound %d duplicate port %d", i, p)
			}
			seen[p] = true
		}
	}
	return nil
}

func supportedProtocol(p string) bool {
	switch p {
	case "vless", "vmess", "trojan", "shadowsocks", "dokodemo-door", "wireguard", "socks":
		return true
	}
	return false
}

func supportedNetwork(n string) bool {
	switch n {
	case "tcp", "ws", "grpc", "httpupgrade", "splithttp", "raw", "kcp", "quic":
		return true
	}
	return false
}

func validateStream(proto string, s *StreamSettings) error {
	if s.Network != "" && !supportedNetwork(s.Network) {
		return fmt.Errorf("unsupported network %q", s.Network)
	}
	switch s.Security {
	case "", "none", "tls", "reality":
	default:
		return fmt.Errorf("unsupported security %q", s.Security)
	}
	if s.Security == "reality" && proto != "vless" {
		return fmt.Errorf("REALITY is only supported with VLESS")
	}
	if s.Security == "reality" && s.RealitySettings == nil {
		return fmt.Errorf("REALITY requires realitySettings")
	}
	if s.Security == "tls" && s.TLSSettings == nil {
		return fmt.Errorf("TLS requires tlsSettings")
	}
	if s.Network == "ws" && s.WSSettings == nil {
		return fmt.Errorf("WS requires wsSettings")
	}
	if s.Network == "grpc" && s.GRPCSettings == nil {
		return fmt.Errorf("gRPC requires grpcSettings")
	}
	if s.Network == "httpupgrade" && s.HTTPUPGSettings == nil {
		return fmt.Errorf("httpupgrade requires httpupgradeSettings")
	}
	if s.Network == "splithttp" && s.XHTTPSettings == nil {
		return fmt.Errorf("xhttp/splithttp requires splithttpSettings")
	}
	return nil
}

// CompatibilityMatrix answers whether a protocol/transport/security combo is valid.
func CompatibilityMatrix() map[string][]string {
	return map[string][]string{
		"vless":        {"tcp", "ws", "grpc", "httpupgrade", "splithttp"},
		"vmess":        {"tcp", "ws", "grpc", "httpupgrade", "splithttp", "kcp"},
		"trojan":       {"tcp", "ws", "grpc", "httpupgrade", "splithttp"},
		"shadowsocks":  {"tcp", "ws", "grpc"},
		"wireguard":    {"tcp"},
		"socks":        {"tcp"},
	}
}

// SecurityFor returns allowed securities per protocol.
func SecurityFor(proto string) []string {
	switch proto {
	case "vless":
		return []string{"none", "tls", "reality"}
	case "vmess":
		return []string{"none", "tls"}
	case "trojan":
		return []string{"tls"}
	case "shadowsocks":
		return []string{"none", "tls"}
	case "wireguard":
		return []string{"none"}
	case "socks", "dokodemo-door":
		return []string{"none", "tls"}
	}
	return []string{"none"}
}

// AllowedTransports returns allowed transports for a protocol.
func AllowedTransports(proto string) []string {
	if v, ok := CompatibilityMatrix()[proto]; ok {
		return v
	}
	return []string{"tcp"}
}

// IsProtocolTransportValid checks basic compatibility.
func IsProtocolTransportValid(proto, transport string) bool {
	for _, t := range AllowedTransports(proto) {
		if t == transport {
			return true
		}
	}
	return false
}

// helper to make a slice from a comma string
func sliceFromCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// sliceFromJSON parses a JSON array string
func sliceFromJSON(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return sliceFromCSV(s)
	}
	return out
}

// mapFromJSON parses a JSON object string
func mapFromJSON(s string) map[string]any {
	if s == "" {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}
