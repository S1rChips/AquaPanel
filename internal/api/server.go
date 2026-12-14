package api

import (
        "context"
        "fmt"
        "io/fs"
        "net/http"
        "strings"
        "time"

        "github.com/aquapanel/aquapanel/internal/api/handlers"
        "github.com/aquapanel/aquapanel/internal/api/middleware"
        "github.com/aquapanel/aquapanel/internal/auth"
        "github.com/aquapanel/aquapanel/internal/config"
        "github.com/aquapanel/aquapanel/internal/logger"
        "github.com/aquapanel/aquapanel/internal/metrics"
        "github.com/aquapanel/aquapanel/internal/subscription"
        "github.com/aquapanel/aquapanel/internal/xray"
        "github.com/gin-contrib/cors"
        "github.com/gin-gonic/gin"
        "gorm.io/gorm"
)

type Server struct {
        cfg     *config.Config
        db      *gorm.DB
        log     *logger.Logger
        xray    *xray.Manager
        sub     *subscription.Service
        hub     *metrics.Hub
        auth    *auth.Service
        version string
        httpSrv *http.Server
}

func NewServer(cfg *config.Config, db *gorm.DB, log *logger.Logger, xrayMgr *xray.Manager, subSvc *subscription.Service, webRoot http.FileSystem, version string) *Server {
        gin.SetMode(gin.ReleaseMode)
        r := gin.New()
        r.Use(gin.Recovery())
        r.Use(middleware.Logger(log))
        r.Use(cors.New(cors.Config{
                AllowOriginFunc:  func(string) bool { return true },
                AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
                AllowHeaders:     []string{"*"},
                ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
                AllowCredentials: true,
                MaxAge:           12 * time.Hour,
        }))
        authSvc := auth.New(db, cfg.JWTSecret, 86400)
        hub := metrics.NewHub()
        hub.Start()

        h := &handlers.Handlers{
                DB:       db,
                Cfg:      cfg,
                Log:      log,
                Xray:     xrayMgr,
                Sub:      subSvc,
                Auth:     authSvc,
                Hub:      hub,
                Version:  version,
        }

        api := r.Group("/api")
        api.Use(middleware.RateLimit())
        // public
        api.POST("/login", h.Login)
        api.POST("/logout", h.Logout)
        api.GET("/subscription/:token", h.SubscriptionRaw) // public sub endpoint
        // health
        api.GET("/health", h.Health)
        // API documentation (public, no secrets)
        api.GET("/docs", h.APIDocs)
        // protected
        authed := api.Group("")
        authed.Use(middleware.Auth(authSvc))
        {
                authed.GET("/me", h.Me)
                authed.POST("/change-password", h.ChangePassword)
                authed.POST("/2fa/setup", h.Setup2FA)
                authed.POST("/2fa/verify", h.Verify2FA)
                authed.POST("/2fa/disable", h.Disable2FA)
                authed.GET("/sessions", h.ListSessions)
                authed.DELETE("/sessions/:id", h.DeleteSession)
                authed.GET("/api-keys", h.ListAPIKeys)
                authed.POST("/api-keys", h.CreateAPIKey)
                authed.DELETE("/api-keys/:id", h.DeleteAPIKey)
                authed.GET("/update/check", h.UpdateCheck)

                // dashboard
                authed.GET("/dashboard", h.Dashboard)
                authed.GET("/metrics/stream", func(c *gin.Context) {
                        hub.ServeWS(c.Writer, c.Request)
                })
                authed.GET("/activities", h.ListActivities)
                authed.GET("/notifications", h.ListNotifications)
                authed.POST("/notifications/:id/read", h.MarkNotificationRead)

                // xray
                authed.GET("/xray/status", h.XrayStatus)
                authed.POST("/xray/start", h.XrayStart)
                authed.POST("/xray/stop", h.XrayStop)
                authed.POST("/xray/restart", h.XrayRestart)
                authed.POST("/xray/restart-recover", h.XrayRestart)
                authed.POST("/xray/validate", h.XrayValidate)
                authed.POST("/xray/regenerate", h.XrayRegenerate)
                authed.POST("/xray/install", h.XrayInstall)
                authed.GET("/xray/logs", h.XrayLogs)

                // inbounds
                authed.GET("/inbounds", h.ListInbounds)
                authed.POST("/inbounds", h.CreateInbound)
                authed.GET("/inbounds/:id", h.GetInbound)
                authed.PUT("/inbounds/:id", h.UpdateInbound)
                authed.DELETE("/inbounds/:id", h.DeleteInbound)
                authed.POST("/inbounds/:id/toggle", h.ToggleInbound)
                authed.POST("/inbounds/bulk", h.BulkInboundOps)
                authed.GET("/inbounds/:id/qr", h.InboundQR)
                authed.POST("/inbounds/import", h.ImportInbound)
                authed.GET("/inbounds/protocols", h.Protocols)
                authed.GET("/inbounds/options", h.InboundOptions)

                // outbounds
                authed.GET("/outbounds", h.ListOutbounds)
                authed.POST("/outbounds", h.CreateOutbound)
                authed.GET("/outbounds/:id", h.GetOutbound)
                authed.PUT("/outbounds/:id", h.UpdateOutbound)
                authed.DELETE("/outbounds/:id", h.DeleteOutbound)
                authed.POST("/outbounds/:id/toggle", h.ToggleOutbound)
                authed.POST("/outbounds/bulk", h.BulkOutboundOps)

                // routing rules
                authed.GET("/routing-rules", h.ListRoutingRules)
                authed.POST("/routing-rules", h.CreateRoutingRule)
                authed.GET("/routing-rules/:id", h.GetRoutingRule)
                authed.PUT("/routing-rules/:id", h.UpdateRoutingRule)
                authed.DELETE("/routing-rules/:id", h.DeleteRoutingRule)
                authed.POST("/routing-rules/:id/toggle", h.ToggleRoutingRule)
                authed.POST("/routing-rules/bulk", h.BulkRoutingOps)
                authed.POST("/routing-rules/reorder", h.ReorderRoutingRules)

                // clients
                authed.GET("/inbounds/:id/clients", h.ListClients)
                authed.POST("/inbounds/:id/clients", h.CreateClient)
                authed.GET("/clients", h.ListAllClients)
                authed.GET("/clients/:id", h.GetClient)
                authed.PUT("/clients/:id", h.UpdateClient)
                authed.DELETE("/clients/:id", h.DeleteClient)
                authed.POST("/clients/:id/toggle", h.ToggleClient)
                authed.POST("/clients/:id/reset-traffic", h.ResetClientTraffic)
                authed.POST("/clients/:id/regen-sub", h.RegenClientSub)
                authed.GET("/clients/:id/qr", h.ClientQR)
                authed.GET("/clients/:id/link", h.ClientLink)
                authed.POST("/clients/bulk", h.BulkClientOps)
                authed.GET("/clients/:id/ips", h.ClientOnlineIPs)
                authed.POST("/clients/:id/renew", h.RenewClient)

                // subscription templates
                authed.GET("/sub-templates", h.ListSubTemplates)
                authed.POST("/sub-templates", h.CreateSubTemplate)
                authed.PUT("/sub-templates/:id", h.UpdateSubTemplate)
                authed.DELETE("/sub-templates/:id", h.DeleteSubTemplate)
                authed.GET("/clients/:id/preview-sub", h.PreviewSub)

                // settings
                authed.GET("/settings", h.ListSettings)
                authed.PUT("/settings", h.UpdateSettings)
                authed.GET("/settings/:key", h.GetSetting)
                authed.PUT("/settings/:key", h.UpdateSetting)

                // packages & orders & payments
                authed.GET("/packages", h.ListPackages)
                authed.POST("/packages", h.CreatePackage)
                authed.PUT("/packages/:id", h.UpdatePackage)
                authed.DELETE("/packages/:id", h.DeletePackage)
                authed.GET("/orders", h.ListOrders)
                authed.POST("/orders", h.CreateOrder)
                authed.PUT("/orders/:id", h.VerifyOrder)
                authed.POST("/orders/:id/reject", h.RejectOrder)
                authed.GET("/payments", h.ListPayments)
                authed.POST("/payments/:id/verify", h.VerifyPayment)
                authed.GET("/discounts", h.ListDiscounts)
                authed.POST("/discounts", h.CreateDiscount)
                authed.DELETE("/discounts/:id", h.DeleteDiscount)

                // nodes
                authed.GET("/nodes", h.ListNodes)
                authed.POST("/nodes", h.CreateNode)
                authed.PUT("/nodes/:id", h.UpdateNode)
                authed.DELETE("/nodes/:id", h.DeleteNode)
                authed.GET("/nodes/:id/health", h.NodeHealth)

                // certificates / ssl
                authed.GET("/certificates", h.ListCertificates)
                authed.POST("/certificates", h.IssueCertificate)
                authed.DELETE("/certificates/:id", h.DeleteCertificate)

                // backups
                authed.GET("/backups", h.ListBackups)
                authed.POST("/backups", h.CreateBackup)
                authed.GET("/backups/:id/download", h.DownloadBackup)
                authed.POST("/backups/restore", h.RestoreBackup)

                // logs
                authed.GET("/logs", h.ListLogs)

                // admins
                authed.GET("/admins", h.ListAdmins)
                authed.POST("/admins", h.CreateAdmin)
                authed.DELETE("/admins/:id", h.DeleteAdmin)

                // telegram users / bot settings
                authed.GET("/telegram/users", h.ListTelegramUsers)
                authed.GET("/telegram/settings", h.ListBotSettings)
                authed.PUT("/telegram/settings", h.UpdateBotSettings)
        }

        // static frontend (SPA fallback)
        if webRoot != nil {
                registerStatic(r, webRoot)
        }

        srv := &http.Server{
                Addr:              cfg.Listen,
                Handler:           r,
                ReadHeaderTimeout: 10 * time.Second,
        }
        return &Server{cfg: cfg, db: db, log: log, xray: xrayMgr, sub: subSvc, hub: hub, auth: authSvc, version: version, httpSrv: srv}
}

func (s *Server) Start() error {
        s.log.Infof("HTTP listening on %s", s.cfg.Listen)
        if s.cfg.TLSEnabled && s.cfg.TLSCert != "" && s.cfg.TLSKey != "" {
                return s.httpSrv.ListenAndServeTLS(s.cfg.TLSCert, s.cfg.TLSKey)
        }
        return s.httpSrv.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
        return s.httpSrv.Shutdown(ctx)
}

// registerStatic serves the embedded SPA with index.html fallback.
func registerStatic(r *gin.Engine, root http.FileSystem) {
        fss := http.FileServer(root)
        r.NoRoute(func(c *gin.Context) {
                path := strings.TrimPrefix(c.Request.URL.Path, "/")
                if path == "" {
                        path = "index.html"
                }
                if f, err := root.Open("/" + path); err == nil {
                        _, _ = f.Stat()
                        _ = f.Close()
                        fss.ServeHTTP(c.Writer, c.Request)
                        return
                }
                // fallback to index.html for SPA
                c.Request.URL.Path = "/"
                fss.ServeHTTP(c.Writer, c.Request)
        })
}

// Ensure FS is used to suppress unused import
var _ = fs.ValidPath
var _ = fmt.Sprintf
