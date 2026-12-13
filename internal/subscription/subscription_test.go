package subscription

import (
	"strings"
	"testing"

	"github.com/aquapanel/aquapanel/internal/config"
	"github.com/aquapanel/aquapanel/internal/models"
)

func newSvc() *Service {
	return NewService(nil, &config.Config{SubPath: "/s", PanelDomain: "vpn.example.com", TLSEnabled: true})
}

func TestVLESSLink(t *testing.T) {
	c := &models.Client{UUID: "11111111-1111-1111-1111-111111111111", Email: "u@x.com", Name: "U"}
	in := &models.Inbound{Protocol: "vless", Port: 443, Network: "ws", Security: "tls",
		TLS: &models.InboundTLS{ServerName: "vpn.example.com"},
		Transport: &models.Transport{Network: "ws", Path: "/ws", Host: "vpn.example.com"}}
	link, err := BuildShareLink(c, in, "vpn.example.com")
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	if !strings.HasPrefix(link, "vless://11111111") {
		t.Errorf("bad link: %s", link)
	}
	if !strings.Contains(link, "type=ws") {
		t.Errorf("missing type=ws: %s", link)
	}
	if !strings.Contains(link, "security=tls") {
		t.Errorf("missing security=tls: %s", link)
	}
}

func TestTrojanLink(t *testing.T) {
	c := &models.Client{Password: "secretpw", Name: "T"}
	in := &models.Inbound{Protocol: "trojan", Port: 443, Network: "tcp", Security: "tls",
		TLS: &models.InboundTLS{ServerName: "vpn.example.com"}}
	link, err := BuildShareLink(c, in, "vpn.example.com")
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	if !strings.HasPrefix(link, "trojan://secretpw@") {
		t.Errorf("bad trojan link: %s", link)
	}
}

func TestSubURL(t *testing.T) {
	svc := newSvc()
	c := &models.Client{SubToken: "abc123"}
	u := svc.SubURL(c)
	if u != "https://vpn.example.com/s/abc123" {
		t.Errorf("bad sub url: %s", u)
	}
}

func TestEnsureToken(t *testing.T) {
	c := &models.Client{}
	EnsureToken(c)
	if c.SubToken == "" || len(c.SubToken) != 32 {
		t.Errorf("token not set or wrong length: %q", c.SubToken)
	}
}

func TestClashOutput(t *testing.T) {
	svc := newSvc()
	c := &models.Client{UUID: "u", Name: "U", Email: "u@x.com"}
	in := &models.Inbound{Protocol: "vless", Port: 443, Network: "tcp", Security: "tls",
		TLS: &models.InboundTLS{ServerName: "x.com"}}
	out, err := svc.GenerateClash(c, in, "x.com", "Aqua")
	if err != nil {
		t.Fatalf("clash: %v", err)
	}
	if !strings.Contains(out, "type: vless") {
		t.Errorf("bad clash output: %s", out)
	}
	if !strings.Contains(out, "AquaPanel") {
		t.Errorf("missing proxy group")
	}
}
