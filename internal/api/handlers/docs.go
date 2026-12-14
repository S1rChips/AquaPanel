package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// EndpointDoc describes a single API route for the documentation endpoint.
type EndpointDoc struct {
	Method      string   `json:"method"`
	Path        string   `json:"path"`
	Description string   `json:"description"`
	Auth        bool     `json:"auth"`
	Tags        []string `json:"tags"`
}

// apiDocs returns the catalog of all AquaPanel HTTP endpoints plus usage
// notes. It is served publicly at GET /api/docs (no secrets included).
func (h *Handlers) APIDocs(c *gin.Context) {
	mon := []string{"monitoring"}
	authz := []string{"auth"}
	adm := []string{"administration"}
	usr := []string{"users & clients"}
	xr := []string{"xray"}
	sys := []string{"system"}

	endpoints := []EndpointDoc{
		// auth (public)
		{http.MethodPost, "/api/login", "Authenticate with username/password (+ TOTP). Returns JWT.", false, authz},
		{http.MethodPost, "/api/logout", "Invalidate the current session.", false, authz},
		{http.MethodGet, "/api/subscription/:token", "Public subscription endpoint (base64 / JSON / Clash by User-Agent).", false, usr},
		{http.MethodGet, "/api/docs", "This endpoint catalog.", false, sys},
		{http.MethodGet, "/api/health", "Liveness probe with panel version.", false, mon},

		// account / security
		{http.MethodGet, "/api/me", "Current admin profile.", true, authz},
		{http.MethodPost, "/api/change-password", "Change own password.", true, authz},
		{http.MethodPost, "/api/2fa/setup", "Generate TOTP secret + QR.", true, authz},
		{http.MethodPost, "/api/2fa/verify", "Confirm TOTP enrollment with a code.", true, authz},
		{http.MethodPost, "/api/2fa/disable", "Disable TOTP for current admin.", true, authz},
		{http.MethodGet, "/api/sessions", "List active sessions.", true, authz},
		{http.MethodGet, "/api/api-keys", "List API keys of current admin.", true, authz},
		{http.MethodPost, "/api/api-keys", "Create API key. Body: {name}. Full key returned once.", true, authz},
		{http.MethodDelete, "/api/api-keys/:id", "Revoke an API key.", true, authz},

		// dashboard / monitoring
		{http.MethodGet, "/api/dashboard", "Aggregate dashboard stats (counts, traffic, system).", true, mon},
		{http.MethodGet, "/api/metrics/stream", "SSE stream of live CPU/RAM/disk/net metrics.", true, mon},
		{http.MethodGet, "/api/traffic/history", "Traffic history buckets.", true, mon},
		{http.MethodGet, "/api/activities", "Recent activity log entries.", true, mon},
		{http.MethodGet, "/api/notifications", "In-app notifications.", true, mon},
		{http.MethodPost, "/api/notifications/:id/read", "Mark notification read.", true, mon},

		// xray
		{http.MethodGet, "/api/xray/status", "Xray process status (pid, uptime, version).", true, xr},
		{http.MethodPost, "/api/xray/start", "Start Xray.", true, xr},
		{http.MethodPost, "/api/xray/stop", "Stop Xray.", true, xr},
		{http.MethodPost, "/api/xray/restart", "Restart Xray.", true, xr},
		{http.MethodPost, "/api/xray/validate", "Validate generated config with xray -test.", true, xr},
		{http.MethodPost, "/api/xray/regenerate", "Regenerate config.json from the database.", true, xr},
		{http.MethodPost, "/api/xray/install", "Install / update Xray-core.", true, xr},
		{http.MethodGet, "/api/xray/logs", "Recent Xray process logs.", true, xr},

		// inbounds
		{http.MethodGet, "/api/inbounds", "List inbounds (?search=).", true, adm},
		{http.MethodPost, "/api/inbounds", "Create inbound (full protocol/transport validation).", true, adm},
		{http.MethodGet, "/api/inbounds/:id", "Get one inbound with clients.", true, adm},
		{http.MethodPut, "/api/inbounds/:id", "Update inbound.", true, adm},
		{http.MethodDelete, "/api/inbounds/:id", "Delete inbound.", true, adm},
		{http.MethodPost, "/api/inbounds/import", "Import vless/vmess/trojan/ss URI.", true, adm},
		{http.MethodPost, "/api/inbounds/bulk", "Bulk enable/disable/delete.", true, adm},

		// clients
		{http.MethodGet, "/api/clients", "List clients (?inbound_id=&search=).", true, usr},
		{http.MethodPost, "/api/clients", "Create client (UUID/password, limits, expiry).", true, usr},
		{http.MethodGet, "/api/clients/:id", "Client detail incl. share links + QR.", true, usr},
		{http.MethodPut, "/api/clients/:id", "Update client.", true, usr},
		{http.MethodDelete, "/api/clients/:id", "Delete client.", true, usr},
		{http.MethodPost, "/api/clients/:id/reset-traffic", "Reset traffic counters.", true, usr},
		{http.MethodPost, "/api/clients/:id/renew", "Extend expiry / traffic.", true, usr},
		{http.MethodGet, "/api/clients/:id/online-ips", "Currently connected IPs.", true, usr},
		{http.MethodPost, "/api/clients/bulk", "Bulk operations.", true, usr},

		// subscriptions
		{http.MethodGet, "/api/subscriptions", "List subscription tokens.", true, usr},
		{http.MethodGet, "/api/sub-templates", "List subscription templates.", true, usr},
		{http.MethodPut, "/api/sub-templates/:id", "Edit a template.", true, usr},

		// settings & system
		{http.MethodGet, "/api/settings", "Get settings map.", true, sys},
		{http.MethodPut, "/api/settings", "Update settings map.", true, sys},
		{http.MethodGet, "/api/logs", "Query logs (?category=&level=&limit=).", true, sys},
		{http.MethodGet, "/api/backups", "List SQLite backups.", true, sys},
		{http.MethodPost, "/api/backups", "Create backup snapshot.", true, sys},
		{http.MethodPost, "/api/backups/:id/restore", "Restore a backup.", true, sys},
		{http.MethodGet, "/api/update/check", "Check GitHub Releases for a newer panel version.", true, sys},

		// nodes / certificates / billing
		{http.MethodGet, "/api/nodes", "List registered nodes + health.", true, adm},
		{http.MethodPost, "/api/nodes", "Register a node.", true, adm},
		{http.MethodGet, "/api/certificates", "List certificates.", true, adm},
		{http.MethodPost, "/api/certificates", "Record / issue a certificate.", true, adm},
		{http.MethodGet, "/api/packages", "List sellable packages.", true, adm},
		{http.MethodGet, "/api/orders", "List orders.", true, adm},
		{http.MethodPost, "/api/orders/:id/verify", "Verify (accept) an order.", true, adm},
		{http.MethodPost, "/api/orders/:id/reject", "Reject an order.", true, adm},
		{http.MethodGet, "/api/admins", "List administrators.", true, adm},
		{http.MethodPost, "/api/admins", "Create administrator.", true, adm},

		// outbounds & routing
		{http.MethodGet, "/api/outbounds", "List outbounds.", true, adm},
		{http.MethodPost, "/api/outbounds", "Create outbound.", true, adm},
		{http.MethodGet, "/api/routing-rules", "List routing rules.", true, adm},
		{http.MethodPost, "/api/routing-rules", "Create routing rule.", true, adm},
	}

	notes := gin.H{
		"base_url":       "/api",
		"auth":           "JWT bearer token from POST /api/login. Send as: Authorization: Bearer <token>. API keys: X-API-Key: <key>.",
		"response_shape": "Success: {\"ok\": true, \"data\": ...}. Error: {\"ok\": false, \"error\": \"message\"}.",
		"subscriptions":  "GET /s/<token> (or /api/subscription/:token). Format auto-detected from User-Agent (clash → YAML, v2ray → JSON, default → base64 links).",
		"pagination":     "Most list endpoints accept ?limit= and ?search=.",
		"websocket":      "Metrics also available via the SSE stream above; no websocket auth handshake required.",
	}

	ok(c, gin.H{
		"name":       "AquaPanel API",
		"version":    h.Version,
		"docs_url":   "/api/docs",
		"notes":      notes,
		"endpoints":  endpoints,
		"cli_tools": gin.H{
			"update": "aquapanel update [--check]",
			"ssl":    "aquapanel ssl -domain panel.example.com",
			"reset":  "aquapanel reset-password",
		},
	})
}
