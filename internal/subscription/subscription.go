package subscription

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aquapanel/aquapanel/internal/config"
	"github.com/aquapanel/aquapanel/internal/models"
	"gorm.io/gorm"
)

type Service struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewService(db *gorm.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// GetByToken fetches a client by subscription token, only if not revoked.
func (s *Service) GetByToken(token string) (*models.Client, *models.Inbound, error) {
	if token == "" {
		return nil, nil, fmt.Errorf("empty token")
	}
	var client models.Client
	if err := s.db.Where("sub_token = ? AND sub_revoked = ?", token, false).First(&client).Error; err != nil {
		return nil, nil, err
	}
	var inbound models.Inbound
	if err := s.db.First(&inbound, client.InboundID).Error; err != nil {
		return nil, nil, err
	}
	s.db.Where("inbound_id = ?", inbound.ID).First(&inbound.TLS)
	s.db.Where("inbound_id = ?", inbound.ID).First(&inbound.Reality)
	s.db.Where("inbound_id = ?", inbound.ID).First(&inbound.Transport)
	return &client, &inbound, nil
}

// RecordAccess updates subscription access statistics.
func (s *Service) RecordAccess(clientID uint) {
	now := time.Now()
	s.db.Model(&models.Client{}).Where("id = ?", clientID).
		Updates(map[string]any{"sub_last_access": now, "sub_access_count": gorm.Expr("sub_access_count + 1")})
}

// BuildShareLink builds a vless/vmess/trojan/ss link for the client.
func BuildShareLink(client *models.Client, inbound *models.Inbound, host string) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		host = inbound.ListenIP
		if host == "" || host == "0.0.0.0" {
			host = "127.0.0.1"
		}
	}
	switch inbound.Protocol {
	case "vless":
		return vlessLink(client, inbound, host)
	case "vmess":
		return vmessLink(client, inbound, host)
	case "trojan":
		return trojanLink(client, inbound, host)
	case "shadowsocks":
		return ssLink(client, inbound, host)
	}
	return "", fmt.Errorf("unsupported protocol %s", inbound.Protocol)
}

func vlessLink(c *models.Client, in *models.Inbound, host string) (string, error) {
	q := url.Values{}
	sec := in.Security
	if sec == "" {
		sec = "none"
	}
	q.Set("type", orDef(in.Network, "tcp"))
	q.Set("security", sec)
	if sec == "tls" && in.TLS != nil {
		if in.TLS.ServerName != "" {
			q.Set("sni", in.TLS.ServerName)
		}
		if in.TLS.ALPN != "" {
			q.Set("alpn", in.TLS.ALPN)
		}
	}
	if sec == "reality" && in.Reality != nil {
		if len(in.Reality.PublicKey) > 0 {
			q.Set("pbk", in.Reality.PublicKey)
		}
		if len(in.Reality.ShortIds) > 0 {
			q.Set("sid", strings.Split(in.Reality.ShortIds, ",")[0])
		}
		sns := strings.Split(in.Reality.ServerNames, ",")
		if len(sns) > 0 {
			q.Set("sni", sns[0])
		}
		q.Set("fp", "chrome")
	}
	if in.Network == "ws" && in.Transport != nil {
		q.Set("path", orDef(in.Transport.Path, "/"))
		if in.Transport.Host != "" {
			q.Set("host", in.Transport.Host)
		}
	}
	if in.Network == "grpc" && in.Transport != nil {
		q.Set("serviceName", orDef(in.Transport.ServiceName, "grpc"))
		if in.Transport.Mode == "multi" {
			q.Set("mode", "multi")
		}
	}
	if in.Network == "httpupgrade" && in.Transport != nil {
		q.Set("path", orDef(in.Transport.Path, "/"))
		if in.Transport.Host != "" {
			q.Set("host", in.Transport.Host)
		}
	}
	if in.Network == "splithttp" && in.Transport != nil {
		q.Set("path", orDef(in.Transport.Path, "/"))
	}
	uuid := c.UUID
	if uuid == "" {
		uuid = "00000000-0000-0000-0000-000000000000"
	}
	network := orDef(in.Network, "tcp")
	_ = network
	link := fmt.Sprintf("vless://%s@%s:%d?%s#%s", uuid, host, in.Port, q.Encode(), url.PathEscape(label(c, in)))
	return link, nil
}

func vmessLink(c *models.Client, in *models.Inbound, host string) (string, error) {
	sec := in.Security
	if sec == "" {
		sec = "none"
	}
	uid := c.UUID
	if uid == "" {
		uid = "00000000-0000-0000-0000-000000000000"
	}
	obj := map[string]any{
		"v": "2",
		"ps": label(c, in),
		"add": host,
		"port": fmt.Sprintf("%d", in.Port),
		"id": uid,
		"aid": "0",
		"scy": "auto",
		"net": orDef(in.Network, "tcp"),
		"type": "none",
		"host": "",
		"path": "",
		"tls": sec,
		"sni": "",
	}
	if in.TLS != nil && sec == "tls" {
		obj["sni"] = in.TLS.ServerName
		obj["host"] = in.TLS.ServerName
	}
	if in.Transport != nil {
		if in.Network == "ws" {
			obj["path"] = orDef(in.Transport.Path, "/")
			obj["host"] = orDef(in.Transport.Host, host)
		}
		if in.Network == "grpc" {
			obj["path"] = orDef(in.Transport.ServiceName, "grpc")
		}
	}
	b, _ := json.Marshal(obj)
	return "vmess://" + base64.StdEncoding.EncodeToString(b), nil
}

func trojanLink(c *models.Client, in *models.Inbound, host string) (string, error) {
	q := url.Values{}
	sec := in.Security
	if sec == "" {
		sec = "tls"
	}
	q.Set("type", orDef(in.Network, "tcp"))
	q.Set("security", sec)
	if in.TLS != nil && sec == "tls" {
		if in.TLS.ServerName != "" {
			q.Set("sni", in.TLS.ServerName)
		}
		if in.TLS.ALPN != "" {
			q.Set("alpn", in.TLS.ALPN)
		}
	}
	if in.Transport != nil && in.Network == "ws" {
		q.Set("path", orDef(in.Transport.Path, "/"))
		if in.Transport.Host != "" {
			q.Set("host", in.Transport.Host)
		}
	}
	pw := c.Password
	if pw == "" {
		pw = c.UUID
	}
	return fmt.Sprintf("trojan://%s@%s:%d?%s#%s", pw, host, in.Port, q.Encode(), url.PathEscape(label(c, in))), nil
}

func ssLink(c *models.Client, in *models.Inbound, host string) (string, error) {
	method := c.Method
	if method == "" {
		method = "aes-256-gcm"
	}
	pw := c.Password
	if pw == "" {
		pw = c.UUID
	}
	userInfo := base64.URLEncoding.EncodeToString([]byte(method + ":" + pw))
	return fmt.Sprintf("ss://%s@%s:%d#%s", userInfo, host, in.Port, url.PathEscape(label(c, in))), nil
}

func label(c *models.Client, in *models.Inbound) string {
	if c.Name != "" {
		return c.Name
	}
	if c.Email != "" {
		return c.Email
	}
	return in.Remark
}

func orDef(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

// GenerateRaw returns a base64-encoded list of links (one per inbound of the client).
// In this simple model, one client has one inbound, so return a single link encoded.
func (s *Service) GenerateRaw(client *models.Client, inbound *models.Inbound, host string) (string, error) {
	link, err := BuildShareLink(client, inbound, host)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString([]byte(link)), nil
}

// GenerateJSON returns a v2ray JSON-ish subscription payload.
func (s *Service) GenerateJSON(client *models.Client, inbound *models.Inbound, host string) (string, error) {
	link, err := BuildShareLink(client, inbound, host)
	if err != nil {
		return "", err
	}
	obj := map[string]any{
		"version":      "1",
		"sub_title":    "AquaPanel Subscription",
		"email":        client.Email,
		"link":         link,
		"upload":       client.Up,
		"download":     client.Down,
		"total":        client.TotalGB,
		"expire":       client.ExpiryTime,
		"protocol":     inbound.Protocol,
		"address":      host,
		"port":         inbound.Port,
	}
	b, _ := json.MarshalIndent(obj, "", "  ")
	return string(b), nil
}

// GenerateClash returns a Clash/Mihomo compatible YAML config.
func (s *Service) GenerateClash(client *models.Client, inbound *models.Inbound, host, brandName string) (string, error) {
	name := label(client, inbound)
	var sb strings.Builder
	sb.WriteString("# Clash/Mihomo subscription - generated by AquaPanel\n")
	sb.WriteString("port: 7890\nsocks-port: 7891\nallow-lan: false\nmode: rule\nlog-level: info\n\n")
	sb.WriteString("proxies:\n")
	switch inbound.Protocol {
	case "vless":
		yamlVLESS(&sb, name, client, inbound, host)
	case "vmess":
		yamlVMess(&sb, name, client, inbound, host)
	case "trojan":
		yamlTrojan(&sb, name, client, inbound, host)
	case "shadowsocks":
		yamlSS(&sb, name, client, inbound, host)
	default:
		return "", fmt.Errorf("unsupported protocol %s", inbound.Protocol)
	}
	sb.WriteString("\nproxy-groups:\n  - name: AquaPanel\n    type: select\n    proxies:\n      - ")
	sb.WriteString(name)
	sb.WriteString("\n\nrules:\n  - MATCH,AquaPanel\n")
	return sb.String(), nil
}

func yamlVLESS(sb *strings.Builder, name string, c *models.Client, in *models.Inbound, host string) {
	sb.WriteString(fmt.Sprintf("  - name: %q\n", name))
	sb.WriteString("    type: vless\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", host))
	sb.WriteString(fmt.Sprintf("    port: %d\n", in.Port))
	sb.WriteString(fmt.Sprintf("    uuid: %s\n", c.UUID))
	sb.WriteString("    network: " + orDef(in.Network, "tcp") + "\n")
	sec := in.Security
	if sec == "" {
		sec = "none"
	}
	sb.WriteString("    tls: " + (map[bool]string{true: "true", false: "false"}[sec == "tls"]) + "\n")
	if sec == "tls" && in.TLS != nil {
		sb.WriteString(fmt.Sprintf("    servername: %s\n", in.TLS.ServerName))
	}
	if in.Network == "ws" && in.Transport != nil {
		sb.WriteString("    ws-opts:\n")
		sb.WriteString(fmt.Sprintf("      path: %q\n", orDef(in.Transport.Path, "/")))
		if in.Transport.Host != "" {
			sb.WriteString(fmt.Sprintf("      headers:\n        Host: %s\n", in.Transport.Host))
		}
	}
	if in.Network == "grpc" && in.Transport != nil {
		sb.WriteString(fmt.Sprintf("    grpc-opts:\n      grpc-service-name: %q\n", orDef(in.Transport.ServiceName, "grpc")))
	}
}

func yamlVMess(sb *strings.Builder, name string, c *models.Client, in *models.Inbound, host string) {
	sb.WriteString(fmt.Sprintf("  - name: %q\n", name))
	sb.WriteString("    type: vmess\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", host))
	sb.WriteString(fmt.Sprintf("    port: %d\n", in.Port))
	sb.WriteString(fmt.Sprintf("    uuid: %s\n", c.UUID))
	sb.WriteString("    alterId: 0\n")
	sb.WriteString("    cipher: auto\n")
	sb.WriteString("    network: " + orDef(in.Network, "tcp") + "\n")
	if in.TLS != nil && in.Security == "tls" {
		sb.WriteString("    tls: true\n")
		sb.WriteString(fmt.Sprintf("    servername: %s\n", in.TLS.ServerName))
	}
	if in.Network == "ws" && in.Transport != nil {
		sb.WriteString("    ws-opts:\n")
		sb.WriteString(fmt.Sprintf("      path: %q\n", orDef(in.Transport.Path, "/")))
		if in.Transport.Host != "" {
			sb.WriteString(fmt.Sprintf("      headers:\n        Host: %s\n", in.Transport.Host))
		}
	}
}

func yamlTrojan(sb *strings.Builder, name string, c *models.Client, in *models.Inbound, host string) {
	sb.WriteString(fmt.Sprintf("  - name: %q\n", name))
	sb.WriteString("    type: trojan\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", host))
	sb.WriteString(fmt.Sprintf("    port: %d\n", in.Port))
	pw := c.Password
	if pw == "" {
		pw = c.UUID
	}
	sb.WriteString(fmt.Sprintf("    password: %q\n", pw))
	if in.TLS != nil {
		sb.WriteString(fmt.Sprintf("    sni: %s\n", in.TLS.ServerName))
	}
}

func yamlSS(sb *strings.Builder, name string, c *models.Client, in *models.Inbound, host string) {
	sb.WriteString(fmt.Sprintf("  - name: %q\n", name))
	sb.WriteString("    type: ss\n")
	sb.WriteString(fmt.Sprintf("    server: %s\n", host))
	sb.WriteString(fmt.Sprintf("    port: %d\n", in.Port))
	method := c.Method
	if method == "" {
		method = "aes-256-gcm"
	}
	pw := c.Password
	if pw == "" {
		pw = c.UUID
	}
	sb.WriteString(fmt.Sprintf("    cipher: %s\n", method))
	sb.WriteString(fmt.Sprintf("    password: %q\n", pw))
}

// RenderWithTemplate renders output according to a subscription template.
func (s *Service) RenderWithTemplate(tpl *models.SubscriptionTemplate, client *models.Client, inbound *models.Inbound, host string) (string, string, error) {
	// returns (body, contentType)
	switch tpl.Format {
	case "raw", "":
		body, err := s.GenerateRaw(client, inbound, host)
		return body, "text/plain; charset=utf-8", err
	case "json":
		body, err := s.GenerateJSON(client, inbound, host)
		return body, "application/json; charset=utf-8", err
	case "clash":
		body, err := s.GenerateClash(client, inbound, host, tpl.BrandName)
		return body, "text/yaml; charset=utf-8", err
	}
	return "", "", fmt.Errorf("unknown format %s", tpl.Format)
}

// SubURL builds the public subscription URL for a client.
func (s *Service) SubURL(client *models.Client) string {
	domain := s.cfg.SubDomain
	if domain == "" {
		domain = s.cfg.PanelDomain
	}
	if domain == "" {
		domain = "localhost"
	}
	// normalize: strip scheme if present
	domain = strings.TrimPrefix(strings.TrimPrefix(domain, "https://"), "http://")
	domain = strings.TrimSuffix(domain, "/")
	scheme := "https"
	if !s.cfg.TLSEnabled {
		scheme = "http"
	}
	path := strings.Trim(s.cfg.SubPath, "/")
	if path == "" {
		path = "s"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, domain, path, client.SubToken)
}

// Template helpers
func (s *Service) ListTemplates() ([]models.SubscriptionTemplate, error) {
	var t []models.SubscriptionTemplate
	err := s.db.Order("is_default desc, name asc").Find(&t).Error
	return t, err
}

func (s *Service) GetTemplate(id uint) (*models.SubscriptionTemplate, error) {
	var t models.SubscriptionTemplate
	err := s.db.First(&t, id).Error
	return &t, err
}

func (s *Service) CreateTemplate(t *models.SubscriptionTemplate) error {
	return s.db.Create(t).Error
}

func (s *Service) UpdateTemplate(t *models.SubscriptionTemplate) error {
	return s.db.Save(t).Error
}

func (s *Service) DeleteTemplate(id uint) error {
	var t models.SubscriptionTemplate
	if err := s.db.First(&t, id).Error; err != nil {
		return err
	}
	if t.IsBuiltin {
		return fmt.Errorf("cannot delete builtin template")
	}
	return s.db.Delete(&t).Error
}

// Ensure client has a subscription token
func EnsureToken(c *models.Client) {
	if c.SubToken == "" {
		c.SubToken = genToken(16)
	}
}

func genToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// time helper
var _ = time.Now
