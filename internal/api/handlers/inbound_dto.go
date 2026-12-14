package handlers

import (
        "encoding/json"
        "fmt"

        "github.com/aquapanel/aquapanel/internal/models"
)

// inboundDTO is the wire format for inbound create/update.
// Expiry is a string so empty/datetime-local values bind cleanly.
type inboundDTO struct {
        ID           uint   `json:"id"`
        Remark       string `json:"remark"`
        Protocol     string `json:"protocol"`
        Port         int    `json:"port"`
        ListenIP     string `json:"listen_ip"`
        ListenDomain string `json:"listen_domain"`
        Network      string `json:"network"`
        Security     string `json:"security"`
        Tag          string `json:"tag"`
        Enable       bool   `json:"enable"`
        Total        int64  `json:"total"`
        Expiry       string `json:"expiry"`

        // 3x-ui compatible fields
        Settings      string `json:"settings"`
        Flow          string `json:"flow"`
        FP            string `json:"fp"`
        SpiderX       string `json:"spider_x"`
        PublicKey     string `json:"public_key"`
        ShortIds      string `json:"short_ids"`
        Fallback      string `json:"fallback"`
        Mux           string `json:"mux"`
        ProxyProtocol bool   `json:"proxy_protocol"`
        Alpn          string `json:"alpn"`

        TLS       *models.InboundTLS `json:"tls"`
        Reality   *models.Reality    `json:"reality"`
        Transport *models.Transport  `json:"transport"`
        Sniffing  *models.Sniffing   `json:"sniffing"`
        Allocate  *models.Allocate   `json:"allocate"`
}

func (d *inboundDTO) toModel() *models.Inbound {
        in := &models.Inbound{
                Remark:       d.Remark,
                Protocol:     d.Protocol,
                Port:         d.Port,
                ListenIP:     d.ListenIP,
                ListenDomain: d.ListenDomain,
                Network:      d.Network,
                Security:     d.Security,
                Tag:          d.Tag,
                Enable:       d.Enable,
                Total:        d.Total,
                Expiry:       parseExpiry(d.Expiry),

                // 3x-ui fields
                Settings:       d.Settings,
                Flow:           d.Flow,
                FP:             d.FP,
                SpiderX:        d.SpiderX,
                PublicKey:      d.PublicKey,
                ShortIds:       d.ShortIds,
                Fallback:       d.Fallback,
                Mux:            d.Mux,
                ProxyProtocol:  d.ProxyProtocol,
                Alpn:           d.Alpn,

                TLS:       d.TLS,
                Reality:   d.Reality,
                Transport: d.Transport,
                Sniffing:  d.Sniffing,
                Allocate:  d.Allocate,
        }
        if in.Network == "" {
                in.Network = "tcp"
        }
        if in.Security == "" {
                in.Security = "none"
        }
        if in.Tag == "" && in.Port > 0 {
                in.Tag = fmt.Sprintf("inbound-%d", in.Port)
        }
        if in.ListenIP == "" {
                in.ListenIP = "0.0.0.0"
        }

        // Parse settings JSON
        if in.Settings != "" {
                var settings map[string]any
                if err := json.Unmarshal([]byte(in.Settings), &settings); err == nil {
                        // Apply parsed settings to nested objects if needed
                }
        }

        return in
}
