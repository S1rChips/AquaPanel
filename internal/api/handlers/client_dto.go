package handlers

import (
	"encoding/json"
	"time"

	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/google/uuid"
)

// clientDTO is the wire format for client create/update.
// ExpiryTime is a string so the frontend datetime-local value ("2027-01-13T10:00")
// and the empty string both bind cleanly. It is converted to *time.Time server-side.
type clientDTO struct {
	ID          uint   `json:"id"`
	InboundID   uint   `json:"inbound_id"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Description string `json:"description"`
	UUID        string `json:"uuid"`
	Password    string `json:"password"`
	Method      string `json:"method"`
	Flow        string `json:"flow"`
	Enable      bool   `json:"enable"`
	TotalGB     int64  `json:"total_gb"`
	ExpiryTime  string `json:"expiry_time"`
	LimitIP     int    `json:"limit_ip"`
	Tags        string `json:"tags"`
	Group       string `json:"group"`
	ResetDay    int    `json:"reset_day"`
}

// parseExpiry converts a flexible string to *time.Time (nil = no expiry).
// Accepted: "" (none), RFC3339, "2006-01-02 15:04" (datetime-local), "2006-01-02".
func parseExpiry(s string) *time.Time {
	s = trim(s)
	if s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '"') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '"') {
		s = s[:len(s)-1]
	}
	return s
}

// applyDTO copies editable fields from the DTO onto a model, filling defaults.
func applyDTO(c *models.Client, d *clientDTO) {
	c.InboundID = d.InboundID
	c.Email = d.Email
	c.Name = d.Name
	c.Description = d.Description
	if d.UUID != "" {
		c.UUID = d.UUID
	}
	if c.UUID == "" {
		c.UUID = uuid.NewString()
	}
	c.Password = d.Password
	c.Method = d.Method
	c.Flow = d.Flow
	c.Enable = d.Enable
	c.TotalGB = d.TotalGB
	c.ExpiryTime = parseExpiry(d.ExpiryTime)
	c.LimitIP = d.LimitIP
	c.Tags = d.Tags
	c.Group = d.Group
	c.ResetDay = d.ResetDay
}

// ensure json import used
var _ = json.Marshal
