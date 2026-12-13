package handlers

import (
	"fmt"

	"github.com/aquapanel/aquapanel/internal/models"
)

// inboundDTO is the wire format for inbound create/update.
// Expiry is a string so empty/datetime-local values bind cleanly.
type inboundDTO struct {
	ID      uint   `json:"id"`
	Remark  string `json:"remark"`
	Protocol string `json:"protocol"`
	Port    int    `json:"port"`
	ListenIP string `json:"listen_ip"`
	Network string `json:"network"`
	Security string `json:"security"`
	Tag     string `json:"tag"`
	Enable  bool   `json:"enable"`
	Total   int64  `json:"total"`
	Expiry  string `json:"expiry"`

	TLS       *models.InboundTLS `json:"tls"`
	Reality   *models.Reality    `json:"reality"`
	Transport *models.Transport  `json:"transport"`
	Sniffing  *models.Sniffing   `json:"sniffing"`
	Allocate  *models.Allocate   `json:"allocate"`
}

func (d *inboundDTO) toModel() *models.Inbound {
	in := &models.Inbound{
		Remark:    d.Remark,
		Protocol:  d.Protocol,
		Port:      d.Port,
		ListenIP:  d.ListenIP,
		Network:   d.Network,
		Security:  d.Security,
		Tag:       d.Tag,
		Enable:    d.Enable,
		Total:     d.Total,
		Expiry:    parseExpiry(d.Expiry),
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
	return in
}
