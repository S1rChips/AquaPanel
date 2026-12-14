package xray

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/google/uuid"
)

// BuildInbound translates a DB Inbound (with its clients) into an Xray InboundConfig.
func BuildInbound(in *models.Inbound, clients []models.Client, serverName string) (InboundConfig, error) {
	if in.Port <= 0 || in.Port > 65535 {
		return InboundConfig{}, fmt.Errorf("invalid port %d", in.Port)
	}
	// Compatibility check: REALITY only for VLESS
	if in.Security == "reality" && in.Protocol != "vless" {
		return InboundConfig{}, fmt.Errorf("REALITY security is only supported with VLESS")
	}
	if !IsProtocolTransportValid(in.Protocol, orDefault(in.Network, "tcp")) {
		return InboundConfig{}, fmt.Errorf("incompatible protocol/transport: %s/%s", in.Protocol, in.Network)
	}
	tag := in.Tag
	if tag == "" {
		tag = fmt.Sprintf("inbound-%d", in.ID)
	}
	cfg := InboundConfig{
		Tag:      tag,
		Port:     in.Port,
		Listen:   in.ListenIP,
		Protocol: in.Protocol,
		Settings: map[string]any{},
	}
	if cfg.Listen == "" {
		cfg.Listen = "0.0.0.0"
	}
	switch in.Protocol {
	case "vless":
		cfg.Settings = buildVLESSSettings(clients)
	case "vmess":
		cfg.Settings = buildVMessSettings(clients)
	case "trojan":
		cfg.Settings = buildTrojanSettings(clients)
	case "shadowsocks":
		cfg.Settings = buildShadowsocksSettings(clients)
	case "wireguard":
		cfg.Settings = buildWireGuardSettings()
	default:
		return InboundConfig{}, fmt.Errorf("unsupported protocol %s", in.Protocol)
	}
	// stream settings
	net := in.Network
	if net == "" {
		net = "tcp"
	}
	sec := in.Security
	if sec == "" {
		sec = "none"
	}
	if net != "tcp" || sec != "none" || in.TLS != nil || in.Reality != nil {
		ss, err := buildStream(in, net, sec, serverName)
		if err != nil {
			return InboundConfig{}, err
		}
		cfg.StreamSettings = ss
	}
	// sniffing default
	if in.Sniffing != nil {
		cfg.Sniffing = map[string]any{
			"enabled":       in.Sniffing.Enabled,
			"destOverride":  sliceFromCSV(in.Sniffing.DestOverride),
			"metadataOnly":  in.Sniffing.MetadataOnly,
			"routeOnly":     in.Sniffing.RouteOnly,
		}
	} else {
		cfg.Sniffing = map[string]any{
			"enabled":      true,
			"destOverride": []string{"http", "tls", "quic"},
		}
	}
	// allocate
	if in.Allocate != nil && in.Allocate.Strategy != "" {
		cfg.Allocate = map[string]any{
			"strategy": in.Allocate.Strategy,
			"refresh":  in.Allocate.Refresh,
		}
	}
	return cfg, nil
}

func buildStream(in *models.Inbound, net, sec, serverName string) (*StreamSettings, error) {
	ss := &StreamSettings{Network: net, Security: sec}
	switch net {
	case "tcp":
		// fine
	case "ws":
		ws := &WSSettings{Path: "/", Host: ""}
		if in.Transport != nil && in.Transport.Network == "ws" {
			ws.Path = orDefault(in.Transport.Path, "/")
			ws.Host = in.Transport.Host
		}
		ss.WSSettings = ws
	case "grpc":
		gc := &GRPCSettings{ServiceName: "grpc"}
		if in.Transport != nil && in.Transport.Network == "grpc" {
			gc.ServiceName = orDefault(in.Transport.ServiceName, "grpc")
			gc.MultiMode = in.Transport.Mode == "multi"
		}
		ss.GRPCSettings = gc
	case "httpupgrade":
		hu := &HTTPUPGSettings{Path: "/"}
		if in.Transport != nil && in.Transport.Network == "httpupgrade" {
			hu.Path = orDefault(in.Transport.Path, "/")
			hu.Host = in.Transport.Host
		}
		ss.HTTPUPGSettings = hu
	case "splithttp":
		xh := &XHTTPSettings{Path: "/", Mode: "auto"}
		if in.Transport != nil && in.Transport.Network == "xhttp" {
			xh.Path = orDefault(in.Transport.Path, "/")
			xh.Host = in.Transport.Host
			xh.Mode = orDefault(in.Transport.Mode, "auto")
		}
		ss.XHTTPSettings = xh
	default:
		return nil, fmt.Errorf("unsupported network %s", net)
	}
	switch sec {
	case "none":
	case "tls":
		if in.TLS == nil {
			return nil, fmt.Errorf("tls selected but no tls config")
		}
		tls := &TLSSettings{
			ServerName: orDefault(in.TLS.ServerName, serverName),
			MinVersion: orDefault(in.TLS.MinVersion, "1.2"),
			MaxVersion: orDefault(in.TLS.MaxVersion, "1.3"),
			ALPN:       sliceFromCSV(in.TLS.ALPN),
			CipherSuites: sliceFromCSV(in.TLS.CipherSuites),
		}
		if in.TLS.CertFile != "" && in.TLS.KeyFile != "" {
			tls.Certificates = []CertEntry{{CertificateFile: in.TLS.CertFile, KeyFile: in.TLS.KeyFile}}
		}
		if len(tls.ALPN) == 0 {
			tls.ALPN = []string{"h2", "http/1.1"}
		}
		ss.TLSSettings = tls
	case "reality":
		if in.Reality == nil {
			return nil, fmt.Errorf("reality selected but no reality config")
		}
		// private key required
		if in.Reality.PrivateKey == "" {
			return nil, fmt.Errorf("reality requires a private key")
		}
		rs := &RealitySettings{
			Show:        in.Reality.Show,
			Dest:        orDefault(in.Reality.Dest, "1.1.1.1:443"),
			Xver:        in.Reality.Xver,
			ServerNames: sliceFromCSV(in.Reality.ServerNames),
			PrivateKey:  in.Reality.PrivateKey,
			ShortIds:    sliceFromCSV(in.Reality.ShortIds),
			SpiderX:     in.Reality.SpiderX,
		}
		if len(rs.ServerNames) == 0 {
			rs.ServerNames = []string{"www.cloudflare.com"}
		}
		if len(rs.ShortIds) == 0 {
			rs.ShortIds = []string{""}
		}
		ss.RealitySettings = rs
	default:
		return nil, fmt.Errorf("unsupported security %s", sec)
	}
	return ss, nil
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func buildVLESSSettings(clients []models.Client) map[string]any {
	var list []map[string]any
	for _, c := range clients {
		if !c.Enable {
			continue
		}
		uid := c.UUID
		if uid == "" {
			uid = uuid.NewString()
		}
		m := map[string]any{
			"id":         uid,
			"email":      c.Email,
			"flow":       c.Flow,
		}
		if c.TotalGB > 0 {
			m["totalGB"] = c.TotalGB
		}
		if c.ExpiryTime != nil {
			m["expiryTime"] = c.ExpiryTime.UnixMilli()
		}
		if c.LimitIP > 0 {
			m["limitIp"] = c.LimitIP
		}
		list = append(list, m)
	}
	return map[string]any{"clients": list, "decryption": "none"}
}

func buildVMessSettings(clients []models.Client) map[string]any {
	var list []map[string]any
	for _, c := range clients {
		if !c.Enable {
			continue
		}
		uid := c.UUID
		if uid == "" {
			uid = uuid.NewString()
		}
		m := map[string]any{
			"id":    uid,
			"email": c.Email,
			"alterId": 0,
			"level": 0,
		}
		if c.TotalGB > 0 {
			m["totalGB"] = c.TotalGB
		}
		if c.ExpiryTime != nil {
			m["expiryTime"] = c.ExpiryTime.UnixMilli()
		}
		list = append(list, m)
	}
	return map[string]any{"clients": list}
}

func buildTrojanSettings(clients []models.Client) map[string]any {
	var list []map[string]any
	for _, c := range clients {
		if !c.Enable {
			continue
		}
		pw := c.Password
		if pw == "" {
			pw = c.UUID
		}
		m := map[string]any{
			"password": pw,
			"email":    c.Email,
		}
		if c.TotalGB > 0 {
			m["totalGB"] = c.TotalGB
		}
		if c.ExpiryTime != nil {
			m["expiryTime"] = c.ExpiryTime.UnixMilli()
		}
		if c.LimitIP > 0 {
			m["limitIp"] = c.LimitIP
		}
		list = append(list, m)
	}
	return map[string]any{"clients": list}
}

func buildShadowsocksSettings(clients []models.Client) map[string]any {
	method := "aes-256-gcm"
	pw := ""
	if len(clients) > 0 {
		if clients[0].Method != "" {
			method = clients[0].Method
		}
		pw = clients[0].Password
		if pw == "" {
			pw = clients[0].UUID
		}
	}
	if pw == "" {
		pw = uuid.NewString()
	}
	return map[string]any{
		"method":   method,
		"password": pw,
		"network":  "tcp,udp",
	}
}

func buildWireGuardSettings() map[string]any {
	return map[string]any{
		"secretKey": "PLACEHOLDER_GENERATE_WG_KEY",
		"address":   []string{"10.0.0.1/32"},
		"peers":     []map[string]any{},
		"mtu":       1280,
	}
}

// BuildOutbound translates a DB Outbound into an Xray OutboundConfig.
func BuildOutbound(o *models.Outbound) (OutboundConfig, error) {
	if o.Tag == "" || o.Protocol == "" {
		return OutboundConfig{}, fmt.Errorf("tag and protocol required")
	}
	cfg := OutboundConfig{
		Tag:      o.Tag,
		Protocol: o.Protocol,
		Settings: mapFromJSON(o.Settings),
	}
	if cfg.Settings == nil {
		cfg.Settings = map[string]any{}
	}
	if o.StreamSettings != "" {
		ss := mapFromJSON(o.StreamSettings)
		if ss != nil {
			cfg.StreamSettings = &StreamSettings{
				Network:        getString(ss, "network"),
				Security:       getString(ss, "security"),
				TLSSettings:    buildTLSSettingsFromMap(ss["tlsSettings"]),
				RealitySettings: buildRealitySettingsFromMap(ss["realitySettings"]),
				WSSettings:     buildWSSettingsFromMap(ss["wsSettings"]),
				GRPCSettings:   buildGRPCSettingsFromMap(ss["grpcSettings"]),
				HTTPUPGSettings: buildHTTPUPGSettingsFromMap(ss["httpupgradeSettings"]),
				XHTTPSettings:  buildXHTTPSettingsFromMap(ss["splithttpSettings"]),
				Sockopt:        buildSockoptFromMap(ss["sockopt"]),
			}
		}
	}
	return cfg, nil
}

func getString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func buildTLSSettingsFromMap(v any) *TLSSettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &TLSSettings{
		ServerName:       getString(m, "serverName"),
		MinVersion:       getString(m, "minVersion"),
		MaxVersion:       getString(m, "maxVersion"),
		ALPN:             getStringArray(m, "alpn"),
		CipherSuites:     getStringArray(m, "cipherSuites"),
		RejectUnknownSNI: getBool(m, "rejectUnknownSNI"),
	}
}

func buildRealitySettingsFromMap(v any) *RealitySettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &RealitySettings{
		Show:        getBool(m, "show"),
		Dest:        getString(m, "dest"),
		Xver:        getInt(m, "xver"),
		ServerNames: getStringArray(m, "serverNames"),
		PrivateKey:  getString(m, "privateKey"),
		ShortIds:    getStringArray(m, "shortIds"),
		SpiderX:     getString(m, "spiderX"),
	}
}

func buildWSSettingsFromMap(v any) *WSSettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &WSSettings{
		Path:    getString(m, "path"),
		Host:    getString(m, "host"),
		Headers: getStringMap(m, "headers"),
	}
}

func buildGRPCSettingsFromMap(v any) *GRPCSettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &GRPCSettings{
		ServiceName: getString(m, "serviceName"),
		MultiMode:   getBool(m, "multiMode"),
	}
}

func buildHTTPUPGSettingsFromMap(v any) *HTTPUPGSettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &HTTPUPGSettings{
		Path: getString(m, "path"),
		Host: getString(m, "host"),
	}
}

func buildXHTTPSettingsFromMap(v any) *XHTTPSettings {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &XHTTPSettings{
		Path:  getString(m, "path"),
		Host:  getString(m, "host"),
		Mode:  getString(m, "mode"),
		Extra: m,
	}
}

func buildSockoptFromMap(v any) *Sockopt {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return &Sockopt{
		TCPFastOpen: getBool(m, "tcpFastOpen"),
		TCPNoDelay:  getBool(m, "tcpNoDelay"),
	}
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getInt(m map[string]any, key string) int {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case float64:
			return int(val)
		case int:
			return val
		}
	}
	return 0
}

func getStringArray(m map[string]any, key string) []string {
	if v, ok := m[key]; ok {
		if arr, ok := v.([]any); ok {
			out := make([]string, 0, len(arr))
			for _, item := range arr {
				if s, ok := item.(string); ok {
					out = append(out, s)
				}
			}
			return out
		}
		if arr, ok := v.([]string); ok {
			return arr
		}
	}
	return nil
}

func getStringMap(m map[string]any, key string) map[string]string {
	if v, ok := m[key]; ok {
		if mm, ok := v.(map[string]any); ok {
			out := make(map[string]string, len(mm))
			for k, val := range mm {
				if s, ok := val.(string); ok {
					out[k] = s
				}
			}
			return out
		}
	}
	return nil
}

// BuildRoutingRule translates a DB RoutingRule into an Xray RoutingRule.
func BuildRoutingRule(r *models.RoutingRule) RoutingRule {
	return RoutingRule{
		Type:        orDefault(r.Type, "field"),
		InboundTag:  sliceFromCSV(r.InboundTags),
		OutboundTag: r.OutboundTag,
		Domain:      sliceFromCSV(r.Domain),
		IP:          sliceFromCSV(r.IP),
		Port:        r.Port,
		Protocol:    sliceFromCSV(r.Protocol),
		Network:     r.Network,
		SourceIP:    sliceFromCSV(r.SourceIP),
		SourcePort:  sliceFromCSV(r.SourcePort),
	}
}

// GenerateFullConfig composes the entire xray config from DB state.
func GenerateFullConfig(inbounds []models.Inbound, clientsByInbound map[uint][]models.Client, serverName string, apiPort int, apiTag, logLevel string, outbounds []models.Outbound, routingRules []models.RoutingRule) (*Config, error) {
	cfg := NewBaseConfig(apiPort, apiTag, logLevel)
	for i := range inbounds {
		in := &inbounds[i]
		if !in.Enable {
			continue
		}
		clients := clientsByInbound[in.ID]
		if clients == nil {
			clients = []models.Client{}
		}
		ic, err := BuildInbound(in, clients, serverName)
		if err != nil {
			return nil, fmt.Errorf("inbound %s: %w", in.Remark, err)
		}
		cfg.Inbounds = append(cfg.Inbounds, ic)
	}
	// Add custom outbounds
	for _, o := range outbounds {
		if !o.Enable {
			continue
		}
		oc, err := BuildOutbound(&o)
		if err != nil {
			return nil, fmt.Errorf("outbound %s: %w", o.Tag, err)
		}
		cfg.Outbounds = append(cfg.Outbounds, oc)
	}
	// Add custom routing rules
	if len(routingRules) > 0 {
		rules := make([]RoutingRule, 0, len(routingRules)+len(cfg.Routing.Rules))
		// Preserve base rules (api, private ip)
		rules = append(rules, cfg.Routing.Rules...)
		for _, r := range routingRules {
			if !r.Enable {
				continue
			}
			rules = append(rules, BuildRoutingRule(&r))
		}
		cfg.Routing.Rules = rules
	}
	return cfg, nil
}

// MarshalJSON helper to pretty print
func PrettyJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}

// Time helpers
var _ = time.Now
var _ = strings.TrimSpace
