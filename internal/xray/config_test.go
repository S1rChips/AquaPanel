package xray

import (
        "strings"
        "testing"

        "github.com/aquapanel/aquapanel/internal/models"
)

func TestValidateBaseConfig(t *testing.T) {
        cfg := NewBaseConfig(10085, "api", "warning")
        if err := cfg.Validate(); err != nil {
                t.Fatalf("base config should validate: %v", err)
        }
        b, err := cfg.Marshal()
        if err != nil {
                t.Fatalf("marshal: %v", err)
        }
        if !strings.Contains(string(b), `"protocol": "dokodemo-door"`) {
                t.Errorf("expected api inbound in output")
        }
}

func TestCompatibilityMatrix(t *testing.T) {
        if !IsProtocolTransportValid("vless", "ws") {
                t.Error("vless+ws should be valid")
        }
        if !IsProtocolTransportValid("shadowsocks", "grpc") {
                t.Error("shadowsocks+grpc should be valid per matrix")
        }
        if IsProtocolTransportValid("wireguard", "ws") {
                t.Error("wireguard+ws should be invalid")
        }
        secs := SecurityFor("vless")
        found := false
        for _, s := range secs {
                if s == "reality" {
                        found = true
                }
        }
        if !found {
                t.Error("vless should support reality")
        }
}

func TestBuildInboundVLESS(t *testing.T) {
        in := &models.Inbound{
                Remark:   "test",
                Protocol: "vless",
                Port:     443,
                Network:  "tcp",
                Security: "none",
                Enable:   true,
        }
        client := models.Client{UUID: "11111111-1111-1111-1111-111111111111", Email: "u@x.com", Enable: true}
        ic, err := BuildInbound(in, []models.Client{client}, "example.com")
        if err != nil {
                t.Fatalf("build: %v", err)
        }
        if ic.Protocol != "vless" {
                t.Errorf("protocol mismatch")
        }
        if ic.Port != 443 {
                t.Errorf("port mismatch")
        }
        clients, ok := ic.Settings["clients"].([]map[string]any)
        if !ok || len(clients) != 1 {
                t.Fatalf("expected 1 client, got %v", ic.Settings["clients"])
        }
        if clients[0]["id"] != "11111111-1111-1111-1111-111111111111" {
                t.Errorf("uuid not set")
        }
}

func TestBuildInboundRealityValidation(t *testing.T) {
        in := &models.Inbound{
                Protocol: "trojan", Port: 443, Network: "tcp", Security: "reality",
                Reality: &models.Reality{PrivateKey: "x"},
        }
        _, err := BuildInbound(in, nil, "x")
        if err == nil {
                t.Error("trojan+reality should fail (reality only for vless)")
        }
}

func TestGenerateFullConfig(t *testing.T) {
        inbounds := []models.Inbound{
                {Remark: "a", Protocol: "vless", Port: 10001, Network: "ws", Security: "none", Enable: true,
                        Transport: &models.Transport{Network: "ws", Path: "/ws"}},
                {Remark: "b", Protocol: "vmess", Port: 10002, Network: "tcp", Security: "tls", Enable: true,
                        TLS: &models.InboundTLS{ServerName: "x.com"}},
        }
        clientsByInbound := map[uint][]models.Client{}
        cfg, err := GenerateFullConfig(inbounds, clientsByInbound, "example.com", 10085, "api", "warning", nil, nil)
        if err != nil {
                t.Fatalf("generate: %v", err)
        }
        if err := cfg.Validate(); err != nil {
                t.Fatalf("validate: %v", err)
        }
        if len(cfg.Inbounds) != 3 { // api + 2 inbounds
                t.Errorf("expected 3 inbounds, got %d", len(cfg.Inbounds))
        }
}

func TestPortCollisionDetection(t *testing.T) {
        cfg := NewBaseConfig(10085, "api", "warning")
        cfg.Inbounds = append(cfg.Inbounds, InboundConfig{
                Tag: "x", Port: 443, Protocol: "vless", Settings: map[string]any{},
        })
        cfg.Inbounds = append(cfg.Inbounds, InboundConfig{
                Tag: "y", Port: 443, Protocol: "vless", Settings: map[string]any{},
        })
        if err := cfg.Validate(); err == nil {
                t.Error("expected port collision error")
        }
}
