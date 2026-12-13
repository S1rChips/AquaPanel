package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/aquapanel/aquapanel/internal/subscription"
	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
)

func generateQR(content string) ([]byte, error) {
	return qrcode.Encode(content, qrcode.Medium, 256)
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}

func readAllReader(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}

// parseShareURI parses a vless/vmess/trojan/ss URI into an Inbound and Client.
func parseShareURI(uri string) (*models.Inbound, *models.Client, error) {
	uri = strings.TrimSpace(uri)
	if uri == "" {
		return nil, nil, fmt.Errorf("empty uri")
	}
	switch {
	case strings.HasPrefix(uri, "vless://"):
		return parseVLESS(uri)
	case strings.HasPrefix(uri, "vmess://"):
		return parseVMess(uri)
	case strings.HasPrefix(uri, "trojan://"):
		return parseTrojan(uri)
	case strings.HasPrefix(uri, "ss://"):
		return parseSS(uri)
	}
	return nil, nil, fmt.Errorf("unsupported uri scheme")
}

func parseVLESS(uri string) (*models.Inbound, *models.Client, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, nil, err
	}
	host := u.Hostname()
	port := 80
	if p := u.Port(); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}
	q := u.Query()
	in := &models.Inbound{
		Remark:   decodeFragment(u.Fragment),
		Protocol: "vless",
		Port:     port,
		ListenIP: "0.0.0.0",
		Network:  orDef(q.Get("type"), "tcp"),
		Security: orDef(q.Get("security"), "none"),
		Tag:      fmt.Sprintf("inbound-%d", port),
		Enable:   true,
	}
	client := &models.Client{
		Email:  decodeFragment(u.Fragment) + "@imported",
		Name:   decodeFragment(u.Fragment),
		Enable: true,
		Flow:   q.Get("flow"),
		UUID:   u.User.Username(),
	}
	if q.Get("security") == "tls" {
		in.TLS = &models.InboundTLS{ServerName: q.Get("sni"), ALPN: q.Get("alpn")}
	}
	if q.Get("type") == "ws" {
		in.Transport = &models.Transport{Network: "ws", Path: q.Get("path"), Host: q.Get("host")}
	}
	if q.Get("type") == "grpc" {
		in.Transport = &models.Transport{Network: "grpc", ServiceName: q.Get("serviceName"), Mode: q.Get("mode")}
	}
	subscription.EnsureToken(client)
	_ = host
	return in, client, nil
}

func parseVMess(uri string) (*models.Inbound, *models.Client, error) {
	body := strings.TrimPrefix(uri, "vmess://")
	data, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		// try URL-safe
		data, err = base64.URLEncoding.DecodeString(body)
		if err != nil {
			return nil, nil, err
		}
	}
	var obj map[string]any
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, nil, err
	}
	getStr := func(k string) string {
		if v, ok := obj[k].(string); ok {
			return v
		}
		return ""
	}
	port := 80
	fmt.Sscanf(getStr("port"), "%d", &port)
	in := &models.Inbound{
		Remark:   getStr("ps"),
		Protocol: "vmess",
		Port:     port,
		ListenIP: "0.0.0.0",
		Network:  orDef(getStr("net"), "tcp"),
		Security: orDef(getStr("tls"), "none"),
		Tag:      fmt.Sprintf("inbound-%d", port),
		Enable:   true,
	}
	client := &models.Client{
		UUID:   getStr("id"),
		Email:  getStr("ps") + "@imported",
		Name:   getStr("ps"),
		Enable: true,
	}
	if getStr("tls") == "tls" {
		in.TLS = &models.InboundTLS{ServerName: getStr("sni")}
	}
	if getStr("net") == "ws" {
		in.Transport = &models.Transport{Network: "ws", Path: getStr("path"), Host: getStr("host")}
	}
	subscription.EnsureToken(client)
	return in, client, nil
}

func parseTrojan(uri string) (*models.Inbound, *models.Client, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, nil, err
	}
	port := 443
	if p := u.Port(); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}
	q := u.Query()
	in := &models.Inbound{
		Remark:   decodeFragment(u.Fragment),
		Protocol: "trojan",
		Port:     port,
		ListenIP: "0.0.0.0",
		Network:  orDef(q.Get("type"), "tcp"),
		Security: "tls",
		Tag:      fmt.Sprintf("inbound-%d", port),
		Enable:   true,
	}
	pw, _ := u.User.Password()
	if pw == "" {
		pw = u.User.Username()
	}
	client := &models.Client{
		Password: pw,
		Email:    decodeFragment(u.Fragment) + "@imported",
		Name:     decodeFragment(u.Fragment),
		Enable:   true,
	}
	if sni := q.Get("sni"); sni != "" {
		in.TLS = &models.InboundTLS{ServerName: sni, ALPN: q.Get("alpn")}
	} else {
		in.TLS = &models.InboundTLS{ServerName: u.Hostname()}
	}
	if q.Get("type") == "ws" {
		in.Transport = &models.Transport{Network: "ws", Path: q.Get("path"), Host: q.Get("host")}
	}
	subscription.EnsureToken(client)
	return in, client, nil
}

func parseSS(uri string) (*models.Inbound, *models.Client, error) {
	// ss://base64(method:password)@host:port#name  OR  ss://base64(method:password@host:port)#name
	body := strings.TrimPrefix(uri, "ss://")
	var name string
	if idx := strings.LastIndex(body, "#"); idx >= 0 {
		name = decodeFragment(body[idx+1:])
		body = body[:idx]
	}
	var userInfo, hostPort string
	if i := strings.Index(body, "@"); i >= 0 {
		userInfo = body[:i]
		hostPort = body[i+1:]
	} else {
		// fully base64
		decoded, err := base64.URLEncoding.DecodeString(body)
		if err != nil {
			decoded, err = base64.StdEncoding.DecodeString(body)
			if err != nil {
				return nil, nil, err
			}
		}
		s := string(decoded)
		if i := strings.Index(s, "@"); i >= 0 {
			userInfo = s[:i]
			hostPort = s[i+1:]
		}
	}
	if userInfo != "" {
		// may itself be base64
		if !strings.Contains(userInfo, ":") {
			if dec, err := base64.URLEncoding.DecodeString(userInfo); err == nil {
				userInfo = string(dec)
			} else if dec, err := base64.StdEncoding.DecodeString(userInfo); err == nil {
				userInfo = string(dec)
			}
		}
	}
	parts := strings.SplitN(userInfo, ":", 2)
	if len(parts) != 2 {
		return nil, nil, fmt.Errorf("invalid ss userinfo")
	}
	method, pw := parts[0], parts[1]
	host := hostPort
	port := 8388
	if i := strings.LastIndex(hostPort, ":"); i >= 0 {
		host = hostPort[:i]
		fmt.Sscanf(hostPort[i+1:], "%d", &port)
	}
	in := &models.Inbound{
		Remark:   name,
		Protocol: "shadowsocks",
		Port:     port,
		ListenIP: "0.0.0.0",
		Network:  "tcp",
		Security: "none",
		Tag:      fmt.Sprintf("inbound-%d", port),
		Enable:   true,
	}
	client := &models.Client{
		Email:   name + "@imported",
		Name:    name,
		Method:  method,
		Password: pw,
		Enable:  true,
	}
	subscription.EnsureToken(client)
	_ = host
	return in, client, nil
}

func decodeFragment(s string) string {
	d, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return d
}

// ensure imports used
var _ = uuid.NewString
