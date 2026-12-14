package handlers

import (
        "crypto/rand"
        "encoding/base64"
        "encoding/hex"
        "encoding/json"
        "fmt"
        "io"
        "net/http"
        "strconv"
        "strings"
        "time"

        "github.com/aquapanel/aquapanel/internal/auth"
        "github.com/aquapanel/aquapanel/internal/config"
        "github.com/aquapanel/aquapanel/internal/logger"
        "github.com/aquapanel/aquapanel/internal/metrics"
        "github.com/aquapanel/aquapanel/internal/models"
        "github.com/aquapanel/aquapanel/internal/subscription"
        "github.com/aquapanel/aquapanel/internal/util"
        "github.com/aquapanel/aquapanel/internal/xray"
        "github.com/gin-gonic/gin"
        "github.com/google/uuid"
        "gorm.io/gorm"
)

type Handlers struct {
        DB      *gorm.DB
        Cfg     *config.Config
        Log     *logger.Logger
        Xray    *xray.Manager
        Sub     *subscription.Service
        Auth    *auth.Service
        Hub     *metrics.Hub
        Version string
}

func ok(c *gin.Context, data any) {
        c.JSON(http.StatusOK, gin.H{"ok": true, "data": data})
}

func fail(c *gin.Context, code int, msg string) {
        c.JSON(code, gin.H{"ok": false, "error": msg})
}

func adminID(c *gin.Context) uint {
        if v, ok := c.Get("admin_id"); ok {
                if id, ok := v.(uint); ok {
                        return id
                }
        }
        return 0
}

// logActivity records an entry in the activity log. Failures are logged but
// never abort the request that triggered the activity.
func (h *Handlers) logActivity(c *gin.Context, action, resource string, rid uint, details string) {
        a := models.ActivityLog{
                AdminID:    adminID(c),
                Action:     action,
                Resource:   resource,
                ResourceID: rid,
                Details:    details,
                IP:         c.ClientIP(),
        }
        if err := h.DB.Create(&a).Error; err != nil {
                h.Log.Warnf("logActivity %s: %v", action, err)
        }
}

func roleOf(c *gin.Context) string {
        if v, ok := c.Get("role"); ok {
                if s, ok := v.(string); ok {
                        return s
                }
        }
        return ""
}

// ====== Auth ======

func (h *Handlers) Login(c *gin.Context) {
        var body struct {
                Username string `json:"username"`
                Password string `json:"password"`
                TOTP     string `json:"totp"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        admin, token, err := h.Auth.Login(body.Username, body.Password, body.TOTP)
        if err != nil {
                if err == auth.ErrTOTPRequired {
                        fail(c, 202, "totp_required")
                        return
                }
                h.logActivity(c, "login_failed", "admin", 0, "username="+body.Username)
                fail(c, 401, "invalid credentials")
                return
        }
        c.SetCookie("aqua_token", token, 86400, "/", "", false, true)
        h.logActivity(c, "login", "admin", admin.ID, "")
        c.JSON(http.StatusOK, gin.H{"ok": true, "data": gin.H{
                "token":    token,
                "admin":    admin,
                "version":  h.Version,
        }})
}

func (h *Handlers) Logout(c *gin.Context) {
        c.SetCookie("aqua_token", "", -1, "/", "", false, true)
        ok(c, nil)
}

func (h *Handlers) Me(c *gin.Context) {
        var admin models.Admin
        id := adminID(c)
        if err := h.DB.First(&admin, id).Error; err != nil {
                fail(c, 404, "admin not found")
                return
        }
        ok(c, admin)
}

func (h *Handlers) ChangePassword(c *gin.Context) {
        var body struct {
                Old string `json:"old_password"`
                New string `json:"new_password"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if err := h.Auth.ChangePassword(adminID(c), body.Old, body.New); err != nil {
                fail(c, 400, err.Error())
                return
        }
        h.logActivity(c, "change_password", "admin", adminID(c), "")
        ok(c, nil)
}

func (h *Handlers) Setup2FA(c *gin.Context) {
        var admin models.Admin
        if err := h.DB.First(&admin, adminID(c)).Error; err != nil {
                fail(c, 404, "admin not found")
                return
        }
        secret, url, err := auth.GenerateTOTPSecret(admin.Username, "AquaPanel")
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        admin.TOTPSecret = secret
        h.DB.Save(&admin)
        ok(c, gin.H{"secret": secret, "url": url})
}

func (h *Handlers) Verify2FA(c *gin.Context) {
        var body struct {
                Code string `json:"code"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        var admin models.Admin
        if err := h.DB.First(&admin, adminID(c)).Error; err != nil {
                fail(c, 404, "admin not found")
                return
        }
        if !auth.VerifyTOTP(admin.TOTPSecret, body.Code) {
                fail(c, 400, "invalid code")
                return
        }
        admin.TOTPEnabled = true
        h.DB.Save(&admin)
        ok(c, nil)
}

func (h *Handlers) Disable2FA(c *gin.Context) {
        var admin models.Admin
        if err := h.DB.First(&admin, adminID(c)).Error; err != nil {
                fail(c, 404, "admin not found")
                return
        }
        admin.TOTPEnabled = false
        admin.TOTPSecret = ""
        h.DB.Save(&admin)
        ok(c, nil)
}

func (h *Handlers) ListSessions(c *gin.Context) {
        var sessions []models.Session
        h.DB.Where("admin_id = ?", adminID(c)).Order("created_at desc").Find(&sessions)
        ok(c, sessions)
}

func (h *Handlers) DeleteSession(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.Session{}, "id = ?", id)
        ok(c, nil)
}

func (h *Handlers) ListAPIKeys(c *gin.Context) {
        var keys []models.APIKey
        h.DB.Where("admin_id = ?", adminID(c)).Find(&keys)
        ok(c, keys)
}

func (h *Handlers) CreateAPIKey(c *gin.Context) {
        var body struct {
                Name string `json:"name"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        key := uuid.NewString() + uuid.NewString()
        k := models.APIKey{Name: body.Name, Key: key, AdminID: adminID(c)}
        if err := h.DB.Create(&k).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        ok(c, gin.H{"id": k.ID, "key": key, "name": k.Name})
}

func (h *Handlers) DeleteAPIKey(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.APIKey{}, "id = ?", id)
        ok(c, nil)
}

// ====== Health ======

func (h *Handlers) Health(c *gin.Context) {
        ok(c, gin.H{"status": "ok", "version": h.Version, "time": time.Now().UTC()})
}

// ====== Update check (GitHub Releases) ======

// UpdateCheck queries the GitHub Releases API for the latest panel version
// and reports whether an update is available. Never fails the request on
// network errors — reports them in the payload instead.
func (h *Handlers) UpdateCheck(c *gin.Context) {
        const repo = "S1rChips/AquaPanel"
        result := gin.H{
                "current":          h.Version,
                "latest":           "",
                "update_available": false,
                "checked":          true,
                "url":              "https://github.com/" + repo + "/releases",
        }
        client := &http.Client{Timeout: 15 * time.Second}
        req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+repo+"/releases/latest", nil)
        if err == nil {
                req.Header.Set("Accept", "application/vnd.github+json")
                var resp *http.Response
                resp, err = client.Do(req)
                if err == nil {
                        defer resp.Body.Close()
                        body, rerr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
                        if rerr == nil && resp.StatusCode == http.StatusOK {
                                var rel struct {
                                        TagName string `json:"tag_name"`
                                        HTMLURL string `json:"html_url"`
                                }
                                if json.Unmarshal(body, &rel) == nil && rel.TagName != "" {
                                        latest := strings.TrimPrefix(rel.TagName, "v")
                                        result["latest"] = latest
                                        // only report an update when the remote
                                        // version is strictly newer (semver)
                                        result["update_available"] = latest != "" && util.VersionGreater(latest, h.Version)
                                        result["url"] = rel.HTMLURL
                                } else {
                                        result["error"] = "unexpected GitHub response"
                                }
                        } else {
                                result["error"] = fmt.Sprintf("GitHub API status %d", resp.StatusCode)
                        }
                } else {
                        result["error"] = "cannot reach github.com: " + err.Error()
                }
        } else {
                result["error"] = err.Error()
        }
        ok(c, result)
}

// ====== Dashboard ======

func (h *Handlers) Dashboard(c *gin.Context) {
        snap := metrics.TakeSnapshot()
        var inboundCount, clientCount, activeClient, expiredClient, onlineClient int64
        h.DB.Model(&models.Inbound{}).Count(&inboundCount)
        h.DB.Model(&models.Client{}).Count(&clientCount)
        h.DB.Model(&models.Client{}).Where("enable = ?", true).Count(&activeClient)
        h.DB.Model(&models.Client{}).Where("expiry_time IS NOT NULL AND expiry_time < ?", time.Now()).Count(&expiredClient)
        cutoff := time.Now().Add(-5 * time.Minute)
        h.DB.Model(&models.Client{}).Where("last_online > ?", cutoff).Count(&onlineClient)
        var totalUp, totalDown int64
        h.DB.Model(&models.Client{}).Select("COALESCE(SUM(up),0)").Scan(&totalUp)
        h.DB.Model(&models.Client{}).Select("COALESCE(SUM(down),0)").Scan(&totalDown)
        xstate, xpid, xstart := h.Xray.State()
        xuptime := 0
        if xstate == "running" {
                xuptime = int(time.Since(xstart).Seconds())
        }
        // traffic chart for last 24h (hourly buckets)
        chart, _ := h.trafficChart(24 * time.Hour)
        ok(c, gin.H{
                "system":         snap,
                "inbounds":       inboundCount,
                "clients":        clientCount,
                "active_clients": activeClient,
                "expired_clients": expiredClient,
                "online_clients": onlineClient,
                "total_up":       totalUp,
                "total_down":     totalDown,
                "xray_state":     xstate,
                "xray_pid":       xpid,
                "xray_uptime":    xuptime,
                "traffic_chart":  chart,
        })
}

func (h *Handlers) trafficChart(d time.Duration) ([]gin.H, error) {
        now := time.Now()
        cutoff := now.Add(-d)
        var stats []models.TrafficStat
        if err := h.DB.Where("stamp > ?", cutoff).Order("stamp asc").Find(&stats).Error; err != nil {
                return nil, err
        }
        // bucket by hour
        buckets := map[string]gin.H{}
        for _, s := range stats {
                key := s.Stamp.Format("2006-01-02 15:00")
                b, ok := buckets[key]
                if !ok {
                        b = gin.H{"ts": key, "up": int64(0), "down": int64(0)}
                        buckets[key] = b
                }
                b["up"] = b["up"].(int64) + s.Up
                b["down"] = b["down"].(int64) + s.Down
        }
        out := []gin.H{}
        for i := 0; i < int(d.Hours()); i++ {
                t := now.Add(time.Duration(-i) * time.Hour).Format("2006-01-02 15:00")
                if b, ok := buckets[t]; ok {
                        out = append([]gin.H{b}, out...)
                } else {
                        out = append([]gin.H{{"ts": t, "up": 0, "down": 0}}, out...)
                }
        }
        return out, nil
}

// ====== Activities / Notifications ======

func (h *Handlers) ListActivities(c *gin.Context) {
        var acts []models.ActivityLog
        q := h.DB.Model(&models.ActivityLog{}).Order("created_at desc")
        if c.Query("limit") != "" {
                if l, err := strconv.Atoi(c.Query("limit")); err == nil {
                        q = q.Limit(l)
                }
        } else {
                q = q.Limit(50)
        }
        q.Find(&acts)
        ok(c, acts)
}

func (h *Handlers) ListNotifications(c *gin.Context) {
        var n []models.Notification
        h.DB.Order("created_at desc").Limit(50).Find(&n)
        ok(c, n)
}

func (h *Handlers) MarkNotificationRead(c *gin.Context) {
        id := c.Param("id")
        h.DB.Model(&models.Notification{}).Where("id = ?", id).Update("read", true)
        ok(c, nil)
}

// ====== Xray ======

func (h *Handlers) XrayStatus(c *gin.Context) {
        ok(c, h.Xray.Status())
}

func (h *Handlers) XrayStart(c *gin.Context) {
        if err := h.Xray.Start(); err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.logActivity(c, "xray_start", "xray", 0, "")
        ok(c, h.Xray.Status())
}

func (h *Handlers) XrayStop(c *gin.Context) {
        if err := h.Xray.Stop(); err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.logActivity(c, "xray_stop", "xray", 0, "")
        ok(c, h.Xray.Status())
}

func (h *Handlers) XrayRestart(c *gin.Context) {
        if err := h.Xray.Restart(); err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.logActivity(c, "xray_restart", "xray", 0, "")
        ok(c, h.Xray.Status())
}

func (h *Handlers) XrayValidate(c *gin.Context) {
        if err := h.Xray.ValidateConfig(); err != nil {
                fail(c, 400, err.Error())
                return
        }
        ok(c, gin.H{"valid": true})
}

func (h *Handlers) XrayRegenerate(c *gin.Context) {
        if err := h.Xray.GenerateConfig(h.Cfg.PanelDomain); err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.logActivity(c, "xray_regenerate", "xray", 0, "")
        ok(c, gin.H{"regenerated": true})
}

func (h *Handlers) XrayLogs(c *gin.Context) {
        ok(c, gin.H{"logs": h.Xray.Logs()})
}

func (h *Handlers) XrayInstall(c *gin.Context) {
        if xray.IsInstalled(h.Cfg.XrayBinary) {
                ok(c, gin.H{"installed": true, "version": xray.Version(h.Cfg.XrayBinary), "path": h.Cfg.XrayBinary})
                return
        }
        path, err := xray.EnsureInstalled(h.Cfg.XrayBinary)
        if err != nil {
                fail(c, 500, "install failed: "+err.Error())
                return
        }
        h.Cfg.XrayBinary = path
        h.logActivity(c, "xray_install", "xray", 0, path)
        ok(c, gin.H{"installed": true, "version": xray.Version(path), "path": path})
}

// ====== Inbounds ======

func (h *Handlers) ListInbounds(c *gin.Context) {
        var inbounds []models.Inbound
        q := h.DB.Model(&models.Inbound{}).Order("id desc")
        if s := c.Query("search"); s != "" {
                q = q.Where("remark LIKE ? OR protocol LIKE ?", "%"+s+"%", "%"+s+"%")
        }
        q.Find(&inbounds)
        for i := range inbounds {
                h.loadNested(&inbounds[i])
                var cc int64
                h.DB.Model(&models.Client{}).Where("inbound_id = ?", inbounds[i].ID).Count(&cc)
                inbounds[i].ClientCount = int(cc)
        }
        ok(c, inbounds)
}

func (h *Handlers) loadNested(in *models.Inbound) {
        h.DB.Where("inbound_id = ?", in.ID).First(&in.TLS)
        h.DB.Where("inbound_id = ?", in.ID).First(&in.Reality)
        h.DB.Where("inbound_id = ?", in.ID).First(&in.Transport)
        h.DB.Where("inbound_id = ?", in.ID).First(&in.Sniffing)
        h.DB.Where("inbound_id = ?", in.ID).First(&in.Allocate)
}

func (h *Handlers) GetInbound(c *gin.Context) {
        id := c.Param("id")
        var in models.Inbound
        if err := h.DB.First(&in, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        h.loadNested(&in)
        ok(c, in)
}

func (h *Handlers) CreateInbound(c *gin.Context) {
        var dto inboundDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        in := dto.toModel()
        if in.Protocol == "" || in.Port == 0 {
                fail(c, 400, "protocol and port required")
                return
        }
        if !xray.IsProtocolTransportValid(in.Protocol, orDef(in.Network, "tcp")) {
                fail(c, 400, "incompatible protocol/transport")
                return
        }
        if h.portTaken(in.Port, 0) {
                fail(c, 400, "port already in use")
                return
        }
        tx := h.DB.Begin()
        if err := tx.Create(in).Error; err != nil {
                tx.Rollback()
                fail(c, 500, err.Error())
                return
        }
        if err := h.saveNested(tx, in); err != nil {
                tx.Rollback()
                fail(c, 500, err.Error())
                return
        }
        tx.Commit()
        h.regenerate()
        h.logActivity(c, "create_inbound", "inbound", in.ID, in.Remark)
        ok(c, in)
}

func (h *Handlers) saveNested(tx *gorm.DB, in *models.Inbound) error {
        if in.TLS != nil {
                in.TLS.InboundID = in.ID
                if err := tx.Save(in.TLS).Error; err != nil {
                        return err
                }
        }
        if in.Reality != nil {
                in.Reality.InboundID = in.ID
                if err := tx.Save(in.Reality).Error; err != nil {
                        return err
                }
        }
        if in.Transport != nil {
                in.Transport.InboundID = in.ID
                if err := tx.Save(in.Transport).Error; err != nil {
                        return err
                }
        }
        if in.Sniffing != nil {
                in.Sniffing.InboundID = in.ID
                if err := tx.Save(in.Sniffing).Error; err != nil {
                        return err
                }
        }
        if in.Allocate != nil {
                in.Allocate.InboundID = in.ID
                if err := tx.Save(in.Allocate).Error; err != nil {
                        return err
                }
        }
        return nil
}

func (h *Handlers) UpdateInbound(c *gin.Context) {
        id := c.Param("id")
        var in models.Inbound
        if err := h.DB.First(&in, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var dto inboundDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        updated := dto.toModel()
        updated.ID = in.ID
        if h.portTaken(updated.Port, int(in.ID)) {
                fail(c, 400, "port already in use")
                return
        }
        tx := h.DB.Begin()
        in.Remark = updated.Remark
        in.Protocol = updated.Protocol
        in.Port = updated.Port
        in.ListenIP = updated.ListenIP
        in.Network = updated.Network
        in.Security = updated.Security
        in.Tag = updated.Tag
        in.Enable = updated.Enable
        in.Total = updated.Total
        in.Expiry = updated.Expiry
        // delete nested then recreate
        tx.Where("inbound_id = ?", in.ID).Delete(&models.InboundTLS{})
        tx.Where("inbound_id = ?", in.ID).Delete(&models.Reality{})
        tx.Where("inbound_id = ?", in.ID).Delete(&models.Transport{})
        tx.Where("inbound_id = ?", in.ID).Delete(&models.Sniffing{})
        tx.Where("inbound_id = ?", in.ID).Delete(&models.Allocate{})
        in.TLS = updated.TLS
        in.Reality = updated.Reality
        in.Transport = updated.Transport
        in.Sniffing = updated.Sniffing
        in.Allocate = updated.Allocate
        if err := tx.Save(&in).Error; err != nil {
                tx.Rollback()
                fail(c, 500, err.Error())
                return
        }
        if err := h.saveNested(tx, &in); err != nil {
                tx.Rollback()
                fail(c, 500, err.Error())
                return
        }
        tx.Commit()
        h.regenerate()
        h.logActivity(c, "update_inbound", "inbound", in.ID, in.Remark)
        ok(c, in)
}

func (h *Handlers) DeleteInbound(c *gin.Context) {
        id := c.Param("id")
        if err := h.DB.Delete(&models.Inbound{}, id).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.DB.Where("inbound_id = ?", id).Delete(&models.Client{})
        h.regenerate()
        h.logActivity(c, "delete_inbound", "inbound", 0, id)
        ok(c, nil)
}

func (h *Handlers) ToggleInbound(c *gin.Context) {
        id := c.Param("id")
        var in models.Inbound
        if err := h.DB.First(&in, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        in.Enable = !in.Enable
        h.DB.Save(&in)
        h.regenerate()
        ok(c, in)
}

func (h *Handlers) BulkInboundOps(c *gin.Context) {
        var body struct {
                IDs   []uint `json:"ids"`
                Op    string `json:"op"` // enable, disable, delete
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        switch body.Op {
        case "enable":
                h.DB.Model(&models.Inbound{}).Where("id IN ?", body.IDs).Update("enable", true)
        case "disable":
                h.DB.Model(&models.Inbound{}).Where("id IN ?", body.IDs).Update("enable", false)
        case "delete":
                h.DB.Where("id IN ?", body.IDs).Delete(&models.Inbound{})
                h.DB.Where("inbound_id IN ?", body.IDs).Delete(&models.Client{})
        default:
                fail(c, 400, "unknown op")
                return
        }
        h.regenerate()
        ok(c, nil)
}

func (h *Handlers) InboundQR(c *gin.Context) {
        id := c.Param("id")
        var in models.Inbound
        if err := h.DB.First(&in, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        h.loadNested(&in)
        var client models.Client
        h.DB.Where("inbound_id = ?", in.ID).First(&client)
        link, _ := subscription.BuildShareLink(&client, &in, h.hostFor())
        if link == "" {
                fail(c, 400, "no share link")
                return
        }
        qrPNG, err := generateQR(link)
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        c.Data(http.StatusOK, "image/png", qrPNG)
}

func (h *Handlers) ImportInbound(c *gin.Context) {
        var body struct {
                URI string `json:"uri"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        in, client, err := parseShareURI(body.URI)
        if err != nil {
                fail(c, 400, err.Error())
                return
        }
        if h.portTaken(in.Port, 0) {
                fail(c, 400, "port already in use")
                return
        }
        tx := h.DB.Begin()
        tx.Create(in)
        client.InboundID = in.ID
        tx.Create(client)
        tx.Commit()
        h.regenerate()
        ok(c, gin.H{"inbound": in, "client": client})
}

func (h *Handlers) Protocols(c *gin.Context) {
        matrix := xray.CompatibilityMatrix()
        out := []gin.H{}
        for proto, transports := range matrix {
                out = append(out, gin.H{
                        "protocol":     proto,
                        "transports":   transports,
                        "securities":   xray.SecurityFor(proto),
                })
        }
        ok(c, out)
}

func (h *Handlers) InboundOptions(c *gin.Context) {
        ok(c, gin.H{
                "protocols":  xray.CompatibilityMatrix(),
                "securities": map[string][]string{
                        "vless":       xray.SecurityFor("vless"),
                        "vmess":       xray.SecurityFor("vmess"),
                        "trojan":      xray.SecurityFor("trojan"),
                        "shadowsocks": xray.SecurityFor("shadowsocks"),
                },
                "transports": []string{"tcp", "ws", "grpc", "httpupgrade", "splithttp"},
                "flows":      []string{"", "xtls-rprx-vision"},
                "ss_methods": []string{"aes-256-gcm", "aes-128-gcm", "chacha20-ietf-poly1305", "2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305"},
        })
}

// ====== Clients ======

func (h *Handlers) ListClients(c *gin.Context) {
        id := c.Param("id")
        var clients []models.Client
        h.DB.Where("inbound_id = ?", id).Order("id desc").Find(&clients)
        ok(c, clients)
}

func (h *Handlers) ListAllClients(c *gin.Context) {
        var clients []models.Client
        q := h.DB.Model(&models.Client{}).Order("id desc")
        if s := c.Query("search"); s != "" {
                q = q.Where("email LIKE ? OR name LIKE ? OR uuid LIKE ?", "%"+s+"%", "%"+s+"%", "%"+s+"%")
        }
        if inbound := c.Query("inbound_id"); inbound != "" {
                q = q.Where("inbound_id = ?", inbound)
        }
        if st := c.Query("status"); st != "" {
                switch st {
                case "active":
                        q = q.Where("enable = ?", true)
                case "disabled":
                        q = q.Where("enable = ?", false)
                case "expired":
                        q = q.Where("expiry_time IS NOT NULL AND expiry_time < ?", time.Now())
                }
        }
        q.Find(&clients)
        ok(c, clients)
}

func (h *Handlers) GetClient(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var in models.Inbound
        h.DB.First(&in, client.InboundID)
        h.loadNested(&in)
        link, _ := subscription.BuildShareLink(&client, &in, h.hostFor())
        subURL := h.Sub.SubURL(&client)
        ok(c, gin.H{"client": client, "inbound": in, "share_link": link, "sub_url": subURL})
}

func (h *Handlers) CreateClient(c *gin.Context) {
        id := c.Param("id")
        inboundID, _ := strconv.ParseUint(id, 10, 64)
        var dto clientDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        dto.InboundID = uint(inboundID)
        // Validate inbound exists
        var inb models.Inbound
        if err := h.DB.First(&inb, inboundID).Error; err != nil {
                fail(c, 400, "inbound not found")
                return
        }
        client := models.Client{}
        applyDTO(&client, &dto)
        subscription.EnsureToken(&client)
        if err := h.DB.Create(&client).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "create_client", "client", client.ID, client.Email)
        ok(c, gin.H{"client": client, "sub_url": h.Sub.SubURL(&client), "sub_token": client.SubToken})
}

func (h *Handlers) UpdateClient(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var dto clientDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        applyDTO(&client, &dto)
        if err := h.DB.Save(&client).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "update_client", "client", client.ID, client.Email)
        ok(c, client)
}

func (h *Handlers) DeleteClient(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.Client{}, id)
        h.regenerate()
        h.logActivity(c, "delete_client", "client", 0, id)
        ok(c, nil)
}

func (h *Handlers) ToggleClient(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        client.Enable = !client.Enable
        h.DB.Save(&client)
        h.regenerate()
        ok(c, client)
}

func (h *Handlers) ResetClientTraffic(c *gin.Context) {
        id := c.Param("id")
        h.DB.Model(&models.Client{}).Where("id = ?", id).Updates(map[string]any{"up": 0, "down": 0})
        h.logActivity(c, "reset_traffic", "client", 0, id)
        ok(c, nil)
}

func (h *Handlers) RegenClientSub(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        client.SubToken = genToken(16)
        client.SubRevoked = false
        h.DB.Save(&client)
        ok(c, gin.H{"sub_url": h.Sub.SubURL(&client)})
}

func (h *Handlers) ClientQR(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var in models.Inbound
        h.DB.First(&in, client.InboundID)
        h.loadNested(&in)
        link, err := subscription.BuildShareLink(&client, &in, h.hostFor())
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        png, err := generateQR(link)
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        c.Data(http.StatusOK, "image/png", png)
}

func (h *Handlers) ClientLink(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var in models.Inbound
        h.DB.First(&in, client.InboundID)
        h.loadNested(&in)
        link, _ := subscription.BuildShareLink(&client, &in, h.hostFor())
        subURL := h.Sub.SubURL(&client)
        ok(c, gin.H{"link": link, "sub_url": subURL})
}

func (h *Handlers) BulkClientOps(c *gin.Context) {
        var body struct {
                IDs []uint `json:"ids"`
                Op  string `json:"op"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        switch body.Op {
        case "enable":
                h.DB.Model(&models.Client{}).Where("id IN ?", body.IDs).Update("enable", true)
        case "disable":
                h.DB.Model(&models.Client{}).Where("id IN ?", body.IDs).Update("enable", false)
        case "delete":
                h.DB.Where("id IN ?", body.IDs).Delete(&models.Client{})
        case "reset_traffic":
                h.DB.Model(&models.Client{}).Where("id IN ?", body.IDs).Updates(map[string]any{"up": 0, "down": 0})
        default:
                fail(c, 400, "unknown op")
                return
        }
        h.regenerate()
        ok(c, nil)
}

func (h *Handlers) ClientOnlineIPs(c *gin.Context) {
        id := c.Param("id")
        var ips []models.OnlineIP
        h.DB.Where("client_id = ?", id).Find(&ips)
        ok(c, ips)
}

func (h *Handlers) RenewClient(c *gin.Context) {
        id := c.Param("id")
        var body struct {
                Days int `json:"days"`
        }
        if err := c.BindJSON(&body); err != nil {
                body.Days = 30
        }
        if body.Days <= 0 {
                body.Days = 30
        }
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var newExpiry time.Time
        if client.ExpiryTime != nil && client.ExpiryTime.After(time.Now()) {
                newExpiry = client.ExpiryTime.AddDate(0, 0, body.Days)
        } else {
                newExpiry = time.Now().AddDate(0, 0, body.Days)
        }
        client.ExpiryTime = &newExpiry
        client.Enable = true
        h.DB.Save(&client)
        ok(c, client)
}

// ====== Subscription ======

func (h *Handlers) SubscriptionRaw(c *gin.Context) {
        token := c.Param("token")
        client, inbound, err := h.Sub.GetByToken(token)
        if err != nil {
                c.String(http.StatusNotFound, "subscription not found")
                return
        }
        // determine format from User-Agent or query
        format := c.DefaultQuery("format", "raw")
        ua := c.GetHeader("User-Agent")
        lcUA := strings.ToLower(ua)
        if strings.Contains(lcUA, "clash") || strings.Contains(lcUA, "mihomo") {
                format = "clash"
        } else if strings.Contains(lcUA, "v2ray") || strings.Contains(lcUA, "sing-box") {
                format = "json"
        }
        var tpl models.SubscriptionTemplate
        if format == "raw" {
                h.DB.Where("format = ? AND is_default = ?", "raw", true).First(&tpl)
        } else {
                h.DB.Where("format = ?", format).Order("is_default desc").First(&tpl)
        }
        if tpl.ID == 0 {
                tpl = models.SubscriptionTemplate{Format: format, BrandName: "AquaPanel", Title: "AquaPanel Subscription"}
        }
        body, ct, err := h.Sub.RenderWithTemplate(&tpl, client, inbound, h.hostFor())
        if err != nil {
                c.String(http.StatusInternalServerError, err.Error())
                return
        }
        h.Sub.RecordAccess(client.ID)
        // subscription headers
        c.Header("Subscription-Userinfo", fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d",
                client.Up, client.Down, client.TotalGB, expireUnix(client.ExpiryTime)))
        c.Header("Profile-Update-Interval", fmt.Sprintf("%d", tpl.UpdateInterval))
        c.Header("Profile-Title", tpl.Title)
        c.Data(http.StatusOK, ct, []byte(body))
}

func (h *Handlers) ListSubTemplates(c *gin.Context) {
        t, err := h.Sub.ListTemplates()
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        ok(c, t)
}

func (h *Handlers) CreateSubTemplate(c *gin.Context) {
        var t models.SubscriptionTemplate
        if err := c.BindJSON(&t); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if t.Format == "" {
                t.Format = "raw"
        }
        if err := h.Sub.CreateTemplate(&t); err != nil {
                fail(c, 500, err.Error())
                return
        }
        ok(c, t)
}

func (h *Handlers) UpdateSubTemplate(c *gin.Context) {
        id := c.Param("id")
        var t models.SubscriptionTemplate
        if err := h.DB.First(&t, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var body models.SubscriptionTemplate
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        t.Name = body.Name
        t.BrandName = body.BrandName
        t.Title = body.Title
        t.ProfileName = body.ProfileName
        t.Description = body.Description
        t.UpdateInterval = body.UpdateInterval
        t.SupportURL = body.SupportURL
        t.Announcement = body.Announcement
        t.CustomHeaders = body.CustomHeaders
        t.UserAgentRules = body.UserAgentRules
        t.Format = body.Format
        t.IsDefault = body.IsDefault
        h.Sub.UpdateTemplate(&t)
        ok(c, t)
}

func (h *Handlers) DeleteSubTemplate(c *gin.Context) {
        id := c.Param("id")
        if err := h.Sub.DeleteTemplate(parseUint(id)); err != nil {
                fail(c, 400, err.Error())
                return
        }
        ok(c, nil)
}

func (h *Handlers) PreviewSub(c *gin.Context) {
        id := c.Param("id")
        var client models.Client
        if err := h.DB.First(&client, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var in models.Inbound
        h.DB.First(&in, client.InboundID)
        h.loadNested(&in)
        link, _ := subscription.BuildShareLink(&client, &in, h.hostFor())
        subURL := h.Sub.SubURL(&client)
        raw, _ := h.Sub.GenerateRaw(&client, &in, h.hostFor())
        jsonOut, _ := h.Sub.GenerateJSON(&client, &in, h.hostFor())
        clash, _ := h.Sub.GenerateClash(&client, &in, h.hostFor(), "AquaPanel")
        ok(c, gin.H{
                "link":    link,
                "sub_url": subURL,
                "raw":     raw,
                "json":    jsonOut,
                "clash":   clash,
        })
}

// ====== Settings ======

func (h *Handlers) ListSettings(c *gin.Context) {
        var settings []models.Setting
        h.DB.Order("`key` asc").Find(&settings)
        out := gin.H{}
        for _, s := range settings {
                out[s.Key] = s.Value
        }
        ok(c, out)
}

func (h *Handlers) GetSetting(c *gin.Context) {
        key := c.Param("key")
        var s models.Setting
        if err := h.DB.Where("`key` = ?", key).First(&s).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        ok(c, s)
}

func (h *Handlers) UpdateSetting(c *gin.Context) {
        key := c.Param("key")
        var body struct {
                Value string `json:"value"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        h.upsertSetting(key, body.Value, "string")
        ok(c, nil)
}

func (h *Handlers) UpdateSettings(c *gin.Context) {
        var body map[string]string
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        for k, v := range body {
                h.upsertSetting(k, v, "string")
        }
        h.logActivity(c, "update_settings", "settings", 0, fmt.Sprintf("%d keys", len(body)))
        ok(c, nil)
}

func (h *Handlers) upsertSetting(key, value, typ string) {
        var s models.Setting
        if err := h.DB.Where("`key` = ?", key).First(&s).Error; err != nil {
                s = models.Setting{Key: key, Value: value, Type: typ}
                h.DB.Create(&s)
                return
        }
        s.Value = value
        if typ != "" {
                s.Type = typ
        }
        h.DB.Save(&s)
}

// ====== Packages / Orders / Payments ======

func (h *Handlers) ListPackages(c *gin.Context) {
        var pkgs []models.Package
        h.DB.Order("sort_order asc, id asc").Find(&pkgs)
        ok(c, pkgs)
}

func (h *Handlers) CreatePackage(c *gin.Context) {
        var p models.Package
        if err := c.BindJSON(&p); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if err := h.DB.Create(&p).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        ok(c, p)
}

func (h *Handlers) UpdatePackage(c *gin.Context) {
        id := c.Param("id")
        var p models.Package
        if err := h.DB.First(&p, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var body models.Package
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        p.Name = body.Name
        p.Description = body.Description
        p.Price = body.Price
        p.Currency = body.Currency
        p.TrafficGB = body.TrafficGB
        p.DurationDays = body.DurationDays
        p.MaxDevices = body.MaxDevices
        p.ProtocolLimit = body.ProtocolLimit
        p.InboundIDs = body.InboundIDs
        p.NodeIDs = body.NodeIDs
        p.Enabled = body.Enabled
        p.IsPromotional = body.IsPromotional
        p.IsRenewable = body.IsRenewable
        p.SortOrder = body.SortOrder
        h.DB.Save(&p)
        ok(c, p)
}

func (h *Handlers) DeletePackage(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.Package{}, id)
        ok(c, nil)
}

func (h *Handlers) ListOrders(c *gin.Context) {
        var orders []models.Order
        q := h.DB.Model(&models.Order{}).Order("id desc")
        if st := c.Query("status"); st != "" {
                q = q.Where("status = ?", st)
        }
        q.Find(&orders)
        ok(c, orders)
}

func (h *Handlers) CreateOrder(c *gin.Context) {
        var o models.Order
        if err := c.BindJSON(&o); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if o.InvoiceCode == "" {
                o.InvoiceCode = "INV-" + strings.ToUpper(uuid.NewString()[:8])
        }
        o.Status = "pending"
        if err := h.DB.Create(&o).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        ok(c, o)
}

func (h *Handlers) VerifyOrder(c *gin.Context) {
        id := c.Param("id")
        var o models.Order
        if err := h.DB.First(&o, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        if o.Status != "pending" {
                fail(c, 400, "order already processed")
                return
        }
        tx := h.DB.Begin()
        now := time.Now()
        o.Status = "paid"
        o.VerifiedBy = adminID(c)
        o.VerifiedAt = &now
        if err := tx.Save(&o).Error; err != nil {
                tx.Rollback()
                fail(c, 500, "save order")
                return
        }
        // auto-deliver: create or extend a client
        if err := h.deliverOrder(tx, &o); err != nil {
                tx.Rollback()
                fail(c, 500, "delivery: "+err.Error())
                return
        }
        o.DeliveredAt = &now
        tx.Save(&o)
        tx.Commit()
        h.regenerate()
        h.logActivity(c, "verify_order", "order", o.ID, o.InvoiceCode)
        ok(c, o)
}

func (h *Handlers) deliverOrder(tx *gorm.DB, o *models.Order) error {
        var pkg models.Package
        if err := tx.First(&pkg, o.PackageID).Error; err != nil {
                return fmt.Errorf("package not found")
        }
        // pick first available inbound matching protocol limit or any inbound
        var in models.Inbound
        q := tx.Where("enable = ?", true)
        if pkg.ProtocolLimit != "" {
                q = q.Where("protocol = ?", pkg.ProtocolLimit)
        }
        if err := q.First(&in).Error; err != nil {
                return fmt.Errorf("no available inbound")
        }
        var client models.Client
        if o.ClientID > 0 {
                tx.First(&client, o.ClientID)
        }
        if client.ID == 0 {
                client = models.Client{
                        InboundID: in.ID,
                        Email:     fmt.Sprintf("user-%d@aqua.local", o.ID),
                        Name:      fmt.Sprintf("Order %s", o.InvoiceCode),
                        UUID:      uuid.NewString(),
                        Enable:    true,
                        TotalGB:   pkg.TrafficGB,
                }
                subscription.EnsureToken(&client)
                if err := tx.Create(&client).Error; err != nil {
                        return err
                }
        } else {
                // extend
                if pkg.DurationDays > 0 {
                        base := time.Now()
                        if client.ExpiryTime != nil && client.ExpiryTime.After(base) {
                                base = *client.ExpiryTime
                        }
                        newExp := base.AddDate(0, 0, pkg.DurationDays)
                        client.ExpiryTime = &newExp
                }
                if pkg.TrafficGB > 0 {
                        client.TotalGB += pkg.TrafficGB
                }
                client.Enable = true
                tx.Save(&client)
        }
        return nil
}

func (h *Handlers) RejectOrder(c *gin.Context) {
        id := c.Param("id")
        var o models.Order
        if err := h.DB.First(&o, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        o.Status = "rejected"
        o.VerifiedBy = adminID(c)
        now := time.Now()
        o.VerifiedAt = &now
        h.DB.Save(&o)
        h.logActivity(c, "reject_order", "order", o.ID, o.InvoiceCode)
        ok(c, o)
}

func (h *Handlers) ListPayments(c *gin.Context) {
        var p []models.Payment
        h.DB.Order("id desc").Find(&p)
        ok(c, p)
}

func (h *Handlers) VerifyPayment(c *gin.Context) {
        id := c.Param("id")
        var p models.Payment
        if err := h.DB.First(&p, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        p.Status = "verified"
        p.VerifiedBy = adminID(c)
        now := time.Now()
        p.VerifiedAt = &now
        h.DB.Save(&p)
        // mark the order as paid and deliver
        var o models.Order
        if err := h.DB.First(&o, p.OrderID).Error; err == nil && o.Status == "pending" {
                o.Status = "paid"
                o.VerifiedBy = adminID(c)
                o.VerifiedAt = &now
                h.DB.Save(&o)
                tx := h.DB.Begin()
                if err := h.deliverOrder(tx, &o); err != nil {
                        tx.Rollback()
                } else {
                        o.DeliveredAt = &now
                        tx.Save(&o)
                        tx.Commit()
                        h.regenerate()
                }
        }
        ok(c, p)
}

func (h *Handlers) ListDiscounts(c *gin.Context) {
        var d []models.DiscountCode
        h.DB.Order("id desc").Find(&d)
        ok(c, d)
}

func (h *Handlers) CreateDiscount(c *gin.Context) {
        var d models.DiscountCode
        if err := c.BindJSON(&d); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if d.Code == "" {
                d.Code = strings.ToUpper(uuid.NewString()[:8])
        }
        h.DB.Create(&d)
        ok(c, d)
}

func (h *Handlers) DeleteDiscount(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.DiscountCode{}, id)
        ok(c, nil)
}

// ====== Nodes ======

func (h *Handlers) ListNodes(c *gin.Context) {
        var nodes []models.Node
        h.DB.Order("id asc").Find(&nodes)
        ok(c, nodes)
}

func (h *Handlers) CreateNode(c *gin.Context) {
        var n models.Node
        if err := c.BindJSON(&n); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if n.APIKey == "" {
                n.APIKey = uuid.NewString()
        }
        n.Status = "offline"
        h.DB.Create(&n)
        ok(c, n)
}

func (h *Handlers) UpdateNode(c *gin.Context) {
        id := c.Param("id")
        var n models.Node
        if err := h.DB.First(&n, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var body models.Node
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        n.Name = body.Name
        n.Address = body.Address
        n.Port = body.Port
        n.Role = body.Role
        n.Location = body.Location
        n.Enabled = body.Enabled
        if body.APIKey != "" {
                n.APIKey = body.APIKey
        }
        h.DB.Save(&n)
        ok(c, n)
}

func (h *Handlers) DeleteNode(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.Node{}, id)
        ok(c, nil)
}

func (h *Handlers) NodeHealth(c *gin.Context) {
        id := c.Param("id")
        var n models.Node
        if err := h.DB.First(&n, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        // In standalone mode, we report last-known status
        ok(c, gin.H{
                "node_id":      n.ID,
                "status":       n.Status,
                "last_seen":    n.LastSeen,
                "cpu":          n.CPU,
                "ram":          n.RAM,
                "disk":         n.Disk,
                "xray_running": n.XrayRunning,
        })
}

// ====== Certificates ======

func (h *Handlers) ListCertificates(c *gin.Context) {
        var certs []models.Certificate
        h.DB.Order("id desc").Find(&certs)
        ok(c, certs)
}

func (h *Handlers) IssueCertificate(c *gin.Context) {
        var body struct {
                Domain  string `json:"domain"`
                WebRoot string `json:"web_root"`
                Email   string `json:"email"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        if body.Domain == "" {
                fail(c, 400, "domain required")
                return
        }
        // Record intent. Actual certbot issuance would happen via the installer CLI on the host.
        cert := models.Certificate{
                Domain:    body.Domain,
                Type:      "letsencrypt",
                CertPath:  fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", body.Domain),
                KeyPath:   fmt.Sprintf("/etc/letsencrypt/live/%s/privkey.pem", body.Domain),
                ChainPath: fmt.Sprintf("/etc/letsencrypt/live/%s/chain.pem", body.Domain),
                Issuer:    "Let's Encrypt",
                AutoRenew: true,
                Provider:  "certbot",
                WebRoot:   body.WebRoot,
        }
        h.DB.Create(&cert)
        h.logActivity(c, "issue_cert", "certificate", cert.ID, body.Domain)
        ok(c, cert)
}

func (h *Handlers) DeleteCertificate(c *gin.Context) {
        id := c.Param("id")
        h.DB.Delete(&models.Certificate{}, id)
        ok(c, nil)
}

// ====== Backups ======

func (h *Handlers) ListBackups(c *gin.Context) {
        var b []models.Backup
        h.DB.Order("id desc").Find(&b)
        ok(c, b)
}

func (h *Handlers) CreateBackup(c *gin.Context) {
        name := fmt.Sprintf("manual-%s.db", time.Now().Format("20060102-150405"))
        dest := h.Cfg.DataDir + "/backups/" + name
        data, err := readFile(h.Cfg.DatabasePath())
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        if err := writeFile(dest, data); err != nil {
                fail(c, 500, err.Error())
                return
        }
        b := models.Backup{Path: dest, Size: int64(len(data)), Type: "db", Auto: false}
        h.DB.Create(&b)
        h.logActivity(c, "create_backup", "backup", b.ID, name)
        ok(c, b)
}

func (h *Handlers) DownloadBackup(c *gin.Context) {
        id := c.Param("id")
        var b models.Backup
        if err := h.DB.First(&b, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        c.FileAttachment(b.Path, fmt.Sprintf("aquapanel-backup-%d.db", b.ID))
}

func (h *Handlers) RestoreBackup(c *gin.Context) {
        file, _, err := c.Request.FormFile("file")
        if err != nil {
                fail(c, 400, "no file")
                return
        }
        defer file.Close()
        data, err := readAllReader(file)
        if err != nil {
                fail(c, 500, err.Error())
                return
        }
        // validate it looks like a SQLite db (magic header "SQLite format 3")
        if len(data) < 16 || string(data[:15]) != "SQLite format 3" {
                fail(c, 400, "not a valid SQLite backup")
                return
        }
        // copy current to .bak first
        current := h.Cfg.DatabasePath()
        bak := current + ".bak"
        _ = copyFile(current, bak)
        if err := writeFile(current, data); err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.logActivity(c, "restore_backup", "backup", 0, "")
        ok(c, gin.H{"restored": true, "note": "restart aquapanel service to apply"})
}

// ====== Logs ======

func (h *Handlers) ListLogs(c *gin.Context) {
        var logs []models.LogEntry
        q := h.DB.Model(&models.LogEntry{}).Order("id desc")
        if cat := c.Query("category"); cat != "" {
                q = q.Where("category = ?", cat)
        }
        if lvl := c.Query("level"); lvl != "" {
                q = q.Where("level = ?", lvl)
        }
        q.Limit(200).Find(&logs)
        ok(c, logs)
}

// ====== Admins ======

func (h *Handlers) ListAdmins(c *gin.Context) {
        a, _ := h.Auth.ListAdmins()
        ok(c, a)
}

func (h *Handlers) CreateAdmin(c *gin.Context) {
        var body struct {
                Username string `json:"username"`
                Password string `json:"password"`
                Email    string `json:"email"`
                Role     string `json:"role"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        a, err := h.Auth.CreateAdmin(body.Username, body.Password, body.Email, body.Role)
        if err != nil {
                fail(c, 400, err.Error())
                return
        }
        h.logActivity(c, "create_admin", "admin", a.ID, body.Username)
        ok(c, a)
}

func (h *Handlers) DeleteAdmin(c *gin.Context) {
        id := c.Param("id")
        if err := h.Auth.DeleteAdmin(parseUint(id)); err != nil {
                fail(c, 400, err.Error())
                return
        }
        ok(c, nil)
}

// ====== Telegram ======

func (h *Handlers) ListTelegramUsers(c *gin.Context) {
        var u []models.TelegramUser
        h.DB.Order("id desc").Find(&u)
        ok(c, u)
}

func (h *Handlers) ListBotSettings(c *gin.Context) {
        var s []models.BotSetting
        h.DB.Order("`key` asc").Find(&s)
        out := gin.H{}
        for _, v := range s {
                out[v.Key] = v.Value
        }
        ok(c, out)
}

func (h *Handlers) UpdateBotSettings(c *gin.Context) {
        var body map[string]string
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        for k, v := range body {
                var s models.BotSetting
                if err := h.DB.Where("`key` = ?", k).First(&s).Error; err != nil {
                        s = models.BotSetting{Key: k, Value: v}
                        h.DB.Create(&s)
                } else {
                        s.Value = v
                        h.DB.Save(&s)
                }
        }
        ok(c, nil)
}

// ====== helpers ======

// ====== Outbounds ======

type outboundDTO struct {
        ID            uint   `json:"id"`
        Tag           string `json:"tag"`
        Protocol      string `json:"protocol"`
        Settings      string `json:"settings"`
        StreamSettings string `json:"stream_settings"`
        Remark        string `json:"remark"`
        Enable        bool   `json:"enable"`
}

func (d *outboundDTO) toModel() *models.Outbound {
        return &models.Outbound{
                Tag:            d.Tag,
                Protocol:       d.Protocol,
                Settings:       d.Settings,
                StreamSettings: d.StreamSettings,
                Remark:         d.Remark,
                Enable:         d.Enable,
        }
}

func (h *Handlers) ListOutbounds(c *gin.Context) {
        var outbounds []models.Outbound
        h.DB.Order("id desc").Find(&outbounds)
        ok(c, outbounds)
}

func (h *Handlers) GetOutbound(c *gin.Context) {
        id := c.Param("id")
        var o models.Outbound
        if err := h.DB.First(&o, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        ok(c, o)
}

func (h *Handlers) CreateOutbound(c *gin.Context) {
        var dto outboundDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        if dto.Tag == "" || dto.Protocol == "" {
                fail(c, 400, "tag and protocol required")
                return
        }
        o := dto.toModel()
        if err := h.DB.Create(o).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "create_outbound", "outbound", o.ID, o.Tag)
        ok(c, o)
}

func (h *Handlers) UpdateOutbound(c *gin.Context) {
        id := c.Param("id")
        var o models.Outbound
        if err := h.DB.First(&o, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var dto outboundDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        updated := dto.toModel()
        updated.ID = o.ID
        if err := h.DB.Save(&updated).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "update_outbound", "outbound", o.ID, o.Tag)
        ok(c, updated)
}

func (h *Handlers) DeleteOutbound(c *gin.Context) {
        id := c.Param("id")
        if err := h.DB.Delete(&models.Outbound{}, id).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "delete_outbound", "outbound", 0, id)
        ok(c, nil)
}

func (h *Handlers) ToggleOutbound(c *gin.Context) {
        id := c.Param("id")
        var o models.Outbound
        if err := h.DB.First(&o, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        o.Enable = !o.Enable
        h.DB.Save(&o)
        h.regenerate()
        ok(c, o)
}

func (h *Handlers) BulkOutboundOps(c *gin.Context) {
        var body struct {
                IDs []uint `json:"ids"`
                Op  string `json:"op"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        switch body.Op {
        case "enable":
                h.DB.Model(&models.Outbound{}).Where("id IN ?", body.IDs).Update("enable", true)
        case "disable":
                h.DB.Model(&models.Outbound{}).Where("id IN ?", body.IDs).Update("enable", false)
        case "delete":
                h.DB.Where("id IN ?", body.IDs).Delete(&models.Outbound{})
        default:
                fail(c, 400, "unknown op")
                return
        }
        h.regenerate()
        ok(c, nil)
}

// ====== Routing Rules ======

type routingRuleDTO struct {
        ID          uint   `json:"id"`
        Type        string `json:"type"`
        InboundTags string `json:"inbound_tags"`
        OutboundTag string `json:"outbound_tag"`
        Domain      string `json:"domain"`
        IP          string `json:"ip"`
        Port        string `json:"port"`
        Protocol    string `json:"protocol"`
        Network     string `json:"network"`
        SourceIP    string `json:"source_ip"`
        SourcePort  string `json:"source_port"`
        Remark      string `json:"remark"`
        Enable      bool   `json:"enable"`
        Priority    int    `json:"priority"`
}

func (d *routingRuleDTO) toModel() *models.RoutingRule {
        return &models.RoutingRule{
                Type:         d.Type,
                InboundTags:  d.InboundTags,
                OutboundTag:  d.OutboundTag,
                Domain:       d.Domain,
                IP:           d.IP,
                Port:         d.Port,
                Protocol:     d.Protocol,
                Network:      d.Network,
                SourceIP:     d.SourceIP,
                SourcePort:   d.SourcePort,
                Remark:       d.Remark,
                Enable:       d.Enable,
                Priority:     d.Priority,
        }
}

func (h *Handlers) ListRoutingRules(c *gin.Context) {
        var rules []models.RoutingRule
        h.DB.Order("priority asc, id asc").Find(&rules)
        ok(c, rules)
}

func (h *Handlers) GetRoutingRule(c *gin.Context) {
        id := c.Param("id")
        var r models.RoutingRule
        if err := h.DB.First(&r, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        ok(c, r)
}

func (h *Handlers) CreateRoutingRule(c *gin.Context) {
        var dto routingRuleDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        if dto.Type == "" || dto.OutboundTag == "" {
                fail(c, 400, "type and outbound_tag required")
                return
        }
        r := dto.toModel()
        if err := h.DB.Create(r).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "create_routing_rule", "routing_rule", r.ID, r.Remark)
        ok(c, r)
}

func (h *Handlers) UpdateRoutingRule(c *gin.Context) {
        id := c.Param("id")
        var r models.RoutingRule
        if err := h.DB.First(&r, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        var dto routingRuleDTO
        if err := c.BindJSON(&dto); err != nil {
                fail(c, 400, "invalid body: "+err.Error())
                return
        }
        updated := dto.toModel()
        updated.ID = r.ID
        if err := h.DB.Save(&updated).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "update_routing_rule", "routing_rule", r.ID, r.Remark)
        ok(c, updated)
}

func (h *Handlers) DeleteRoutingRule(c *gin.Context) {
        id := c.Param("id")
        if err := h.DB.Delete(&models.RoutingRule{}, id).Error; err != nil {
                fail(c, 500, err.Error())
                return
        }
        h.regenerate()
        h.logActivity(c, "delete_routing_rule", "routing_rule", 0, id)
        ok(c, nil)
}

func (h *Handlers) ToggleRoutingRule(c *gin.Context) {
        id := c.Param("id")
        var r models.RoutingRule
        if err := h.DB.First(&r, id).Error; err != nil {
                fail(c, 404, "not found")
                return
        }
        r.Enable = !r.Enable
        h.DB.Save(&r)
        h.regenerate()
        ok(c, r)
}

func (h *Handlers) BulkRoutingOps(c *gin.Context) {
        var body struct {
                IDs []uint `json:"ids"`
                Op  string `json:"op"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        switch body.Op {
        case "enable":
                h.DB.Model(&models.RoutingRule{}).Where("id IN ?", body.IDs).Update("enable", true)
        case "disable":
                h.DB.Model(&models.RoutingRule{}).Where("id IN ?", body.IDs).Update("enable", false)
        case "delete":
                h.DB.Where("id IN ?", body.IDs).Delete(&models.RoutingRule{})
        default:
                fail(c, 400, "unknown op")
                return
        }
        h.regenerate()
        ok(c, nil)
}

func (h *Handlers) ReorderRoutingRules(c *gin.Context) {
        var body struct {
                IDs []uint `json:"ids"`
        }
        if err := c.BindJSON(&body); err != nil {
                fail(c, 400, "invalid body")
                return
        }
        tx := h.DB.Begin()
        for i, id := range body.IDs {
                if err := tx.Model(&models.RoutingRule{}).Where("id = ?", id).Update("priority", i).Error; err != nil {
                        tx.Rollback()
                        fail(c, 500, err.Error())
                        return
                }
        }
        tx.Commit()
        h.regenerate()
        ok(c, nil)
}

func (h *Handlers) regenerate() {
        if err := h.Xray.GenerateConfig(h.Cfg.PanelDomain); err != nil {
                h.Log.Warnf("regenerate xray config: %v", err)
        }
}

func (h *Handlers) hostFor() string {
        if h.Cfg.PanelDomain != "" {
                return strings.TrimPrefix(strings.TrimPrefix(h.Cfg.PanelDomain, "https://"), "http://")
        }
        if h.Cfg.SubDomain != "" {
                return strings.TrimPrefix(strings.TrimPrefix(h.Cfg.SubDomain, "https://"), "http://")
        }
        return ""
}

func (h *Handlers) portTaken(port, excludeID int) bool {
        var cnt int64
        q := h.DB.Model(&models.Inbound{}).Where("port = ?", port)
        if excludeID > 0 {
                q = q.Where("id <> ?", excludeID)
        }
        q.Count(&cnt)
        return cnt > 0
}

func parseUint(s string) uint {
        v, _ := strconv.ParseUint(s, 10, 64)
        return uint(v)
}

func genToken(n int) string {
        b := make([]byte, n)
        if _, err := rand.Read(b); err != nil {
                return fmt.Sprintf("%d", time.Now().UnixNano())
        }
        return hex.EncodeToString(b)
}

func orDef(v, d string) string {
        if v == "" {
                return d
        }
        return v
}

func expireUnix(t *time.Time) int64 {
        if t == nil {
                return 0
        }
        return t.Unix()
}

// readFile and writeFile are in util.go
// stubs referenced from above
var _ = json.Marshal
var _ = base64.StdEncoding
