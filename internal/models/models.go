package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel shared primary key + timestamps
type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Admin user
type Admin struct {
	BaseModel
	Username        string `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash    string `gorm:"size:255;not null" json:"-"`
	Email           string `gorm:"size:255" json:"email"`
	Role            string `gorm:"size:32;default:admin" json:"role"`
	TOTPSecret      string `gorm:"size:64" json:"-"`
	TOTPEnabled     bool   `json:"totp_enabled"`
	LoginSecret     string `gorm:"size:255" json:"-"`
	LastLogin       *time.Time `json:"last_login"`
	LastLoginIP     string `gorm:"size:64" json:"last_login_ip"`
}

type Session struct {
	BaseModel
	AdminID   uint   `gorm:"index" json:"admin_id"`
	Token     string `gorm:"uniqueIndex;size:128;not null" json:"-"`
	IP        string `gorm:"size:64" json:"ip"`
	UserAgent string `gorm:"size:255" json:"user_agent"`
	ExpiresAt time.Time `json:"expires_at"`
}

type APIKey struct {
	BaseModel
	Name      string `gorm:"size:128" json:"name"`
	Key       string `gorm:"uniqueIndex;size:64;not null" json:"-"`
	AdminID   uint   `gorm:"index" json:"admin_id"`
	LastUsed  *time.Time `json:"last_used"`
	ExpiresAt *time.Time `json:"expires_at"`
}

type Setting struct {
	BaseModel
	Key   string `gorm:"uniqueIndex;size:128;not null" json:"key"`
	Value string `gorm:"type:text" json:"value"`
	Type  string `gorm:"size:32" json:"type"` // string, json, int, bool
}

type Inbound struct {
	BaseModel
	Remark         string `gorm:"size:255" json:"remark"`
	Protocol       string `gorm:"size:32;not null;index" json:"protocol"`
	Port           int    `gorm:"uniqueIndex;not null" json:"port"`
	ListenIP       string `gorm:"size:64" json:"listen_ip"`
	ListenDomain   string `gorm:"size:255" json:"listen_domain"`
	Network        string `gorm:"size:32" json:"network"` // tcp, ws, grpc, httpupgrade, xhttp, raw
	Security       string `gorm:"size:32" json:"security"` // none, tls, reality
	TLS            *InboundTLS `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"tls"`
	Reality        *Reality    `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"reality"`
	Transport      *Transport  `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"transport"`
	Sniffing       *Sniffing   `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"sniffing"`
	Allocate       *Allocate   `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"allocate"`
	StreamSettings *StreamSettings `gorm:"foreignKey:InboundID;constraint:OnDelete:CASCADE" json:"stream_settings"`
	Tag            string  `gorm:"size:128;index" json:"tag"`
	Enable         bool    `gorm:"default:true" json:"enable"`
	Up             int64   `gorm:"default:0" json:"up"`
	Down           int64   `gorm:"default:0" json:"down"`
	Total          int64   `gorm:"default:0" json:"total"`
	Expiry         *time.Time `json:"expiry"`
	ClientCount    int       `gorm:"-" json:"client_count"`

	// 3x-ui compatible fields
	Settings       string `gorm:"type:text" json:"settings"`        // JSON string for protocol-specific settings
	Flow           string `gorm:"size:64" json:"flow"`              // xtls-rprx-vision, etc.
	FP             string `gorm:"size:32" json:"fp"`                // fingerprint (chrome, firefox, safari, etc.)
	SpiderX        string `gorm:"size:64" json:"spider_x"`          // REALITY spiderX
	PublicKey      string `gorm:"size:255" json:"public_key"`       // REALITY public key
	ShortIds       string `gorm:"type:text" json:"short_ids"`       // REALITY short IDs comma-separated
	Fallback       string `gorm:"type:text" json:"fallback"`        // Fallback config JSON
	Mux            string `gorm:"type:text" json:"mux"`             // Multiplex settings JSON
	ProxyProtocol  bool   `json:"proxy_protocol"`                   // PROXY protocol
	Alpn           string `gorm:"size:255" json:"alpn"`             // ALPN protocols comma-separated
}

type InboundTLS struct {
	BaseModel
	InboundID   uint   `gorm:"uniqueIndex" json:"inbound_id"`
	ServerName  string `gorm:"size:255" json:"server_name"`
	MinVersion  string `gorm:"size:16" json:"min_version"`
	MaxVersion  string `gorm:"size:16" json:"max_version"`
	CipherSuites string `gorm:"type:text" json:"cipher_suites"`
	CertFile    string `gorm:"size:255" json:"cert_file"`
	KeyFile     string `gorm:"size:255" json:"key_file"`
	ALPN        string `gorm:"size:255" json:"alpn"`
}

type Reality struct {
	BaseModel
	InboundID    uint   `gorm:"uniqueIndex" json:"inbound_id"`
	Show         bool   `json:"show"`
	Dest         string `gorm:"size:255" json:"dest"`
	Xver         int    `json:"xver"`
	ServerNames  string `gorm:"type:text" json:"server_names"`
	PrivateKey   string `gorm:"size:255" json:"private_key"`
	PublicKey    string `gorm:"size:255" json:"public_key"`
	ShortIds     string `gorm:"type:text" json:"short_ids"`
	SpiderX      string `gorm:"size:64" json:"spider_x"`
}

type Transport struct {
	BaseModel
	InboundID   uint   `gorm:"uniqueIndex" json:"inbound_id"`
	Network     string `gorm:"size:32" json:"network"`
	Path        string `gorm:"size:255" json:"path"`
	Host        string `gorm:"size:255" json:"host"`
	ServiceName string `gorm:"size:255" json:"service_name"`
	Mode        string `gorm:"size:32" json:"mode"`
	Headers     string `gorm:"type:text" json:"headers"`
}

type StreamSettings struct {
	BaseModel
	InboundID   uint   `gorm:"uniqueIndex" json:"inbound_id"`
	Network     string `gorm:"size:32" json:"network"`
	Security    string `gorm:"size:32" json:"security"`
	ExternalProxy string `gorm:"type:text" json:"external_proxy"`
	RawJSON      string `gorm:"type:text" json:"raw_json"`
}

type Sniffing struct {
	BaseModel
	InboundID    uint   `gorm:"uniqueIndex" json:"inbound_id"`
	Enabled      bool   `json:"enabled"`
	DestOverride string `gorm:"size:128" json:"dest_override"`
	MetadataOnly bool   `json:"metadata_only"`
	RouteOnly    bool   `json:"route_only"`
}

type Allocate struct {
	BaseModel
	InboundID    uint   `gorm:"uniqueIndex" json:"inbound_id"`
	Strategy     string `gorm:"size:32" json:"strategy"`
	Refresh      int    `json:"refresh"`
}

type Client struct {
	BaseModel
	InboundID   uint   `gorm:"index;not null" json:"inbound_id"`
	Email       string `gorm:"size:255;index" json:"email"`
	Name        string `gorm:"size:255" json:"name"`
	Description string `gorm:"size:255" json:"description"`
	UUID        string `gorm:"size:64;index" json:"uuid"`
	Password    string `gorm:"size:64" json:"-"` // for trojan/shadowsocks
	Method      string `gorm:"size:32" json:"method"` // for shadowsocks
	Flow        string `gorm:"size:64" json:"flow"`
	Enable      bool   `gorm:"default:true" json:"enable"`
	TotalGB     int64  `gorm:"default:0" json:"total_gb"` // 0 = unlimited
	Up          int64  `gorm:"default:0" json:"up"`
	Down        int64  `gorm:"default:0" json:"down"`
	ExpiryTime  *time.Time `json:"expiry_time"`
	LimitIP     int    `gorm:"default:0" json:"limit_ip"`
	SubToken    string `gorm:"uniqueIndex;size:64" json:"-"`
	SubRevoked  bool   `gorm:"default:false" json:"sub_revoked"`
	SubLastAccess *time.Time `json:"sub_last_access"`
	SubAccessCount int    `gorm:"default:0" json:"sub_access_count"`
	Tags        string `gorm:"size:255" json:"tags"`
	Group       string `gorm:"size:64" json:"group"`
	LastOnline  *time.Time `json:"last_online"`
	OnlineIPs   string `gorm:"type:text" json:"online_ips"`
	ResetDay    int    `gorm:"default:0" json:"reset_day"`
}

type OnlineIP struct {
	BaseModel
	ClientID uint   `gorm:"index;not null" json:"client_id"`
	IP       string `gorm:"size:64;index" json:"ip"`
	LastSeen time.Time `json:"last_seen"`
}

type SubscriptionTemplate struct {
	BaseModel
	Name            string `gorm:"size:128;not null" json:"name"`
	BrandName       string `gorm:"size:128" json:"brand_name"`
	Title           string `gorm:"size:255" json:"title"`
	ProfileName     string `gorm:"size:255" json:"profile_name"`
	Description     string `gorm:"type:text" json:"description"`
	UpdateInterval  int    `json:"update_interval"`
	SupportURL      string `gorm:"size:255" json:"support_url"`
	Announcement    string `gorm:"type:text" json:"announcement"`
	CustomHeaders   string `gorm:"type:text" json:"custom_headers"`
	UserAgentRules  string `gorm:"type:text" json:"user_agent_rules"`
	Format          string `gorm:"size:32;default:raw" json:"format"`
	IsDefault       bool   `gorm:"default:false" json:"is_default"`
	IsBuiltin       bool   `gorm:"default:false" json:"is_builtin"`
}

type Package struct {
	BaseModel
	Name           string  `gorm:"size:128;not null" json:"name"`
	Description    string  `gorm:"type:text" json:"description"`
	Price          float64 `gorm:"not null" json:"price"`
	Currency       string  `gorm:"size:8;default:USD" json:"currency"`
	TrafficGB      int64   `json:"traffic_gb"`
	DurationDays   int     `json:"duration_days"`
	MaxDevices     int     `json:"max_devices"`
	ProtocolLimit  string  `gorm:"size:255" json:"protocol_limit"`
	InboundIDs     string  `gorm:"size:255" json:"inbound_ids"`
	NodeIDs        string  `gorm:"size:255" json:"node_ids"`
	Enabled        bool    `gorm:"default:true" json:"enabled"`
	IsPromotional  bool    `gorm:"default:false" json:"is_promotional"`
	IsRenewable    bool    `gorm:"default:true" json:"is_renewable"`
	SortOrder      int     `json:"sort_order"`
}

type Order struct {
	BaseModel
	ClientID     uint    `gorm:"index" json:"client_id"`
	PackageID    uint    `gorm:"index" json:"package_id"`
	NodeID       uint    `gorm:"index" json:"node_id"`
	Amount       float64 `json:"amount"`
	Currency     string  `gorm:"size:8" json:"currency"`
	Status       string  `gorm:"size:32;index;default:pending" json:"status"`
	InvoiceCode  string  `gorm:"uniqueIndex;size:64" json:"invoice_code"`
	PaymentMethod string `gorm:"size:32" json:"payment_method"`
	PaymentRef   string  `gorm:"size:255" json:"payment_ref"`
	ReceiptPath  string  `gorm:"size:255" json:"receipt_path"`
	DiscountCode string  `gorm:"size:64" json:"discount_code"`
	DiscountAmount float64 `json:"discount_amount"`
	Notes        string  `gorm:"type:text" json:"notes"`
	VerifiedBy   uint    `json:"verified_by"`
	VerifiedAt   *time.Time `json:"verified_at"`
	DeliveredAt  *time.Time `json:"delivered_at"`
}

type Payment struct {
	BaseModel
	OrderID      uint    `gorm:"index;not null" json:"order_id"`
	Amount       float64 `json:"amount"`
	Currency     string  `gorm:"size:8" json:"currency"`
	Method       string  `gorm:"size:32" json:"method"`
	Status       string  `gorm:"size:32;default:pending" json:"status"`
	Reference    string  `gorm:"size:255" json:"reference"`
	ReceiptPath  string  `gorm:"size:255" json:"receipt_path"`
	VerifiedBy   uint    `json:"verified_by"`
	VerifiedAt   *time.Time `json:"verified_at"`
	Notes        string  `gorm:"type:text" json:"notes"`
}

type DiscountCode struct {
	BaseModel
	Code        string  `gorm:"uniqueIndex;size:64;not null" json:"code"`
	PackageID   uint    `gorm:"index" json:"package_id"`
	PercentOff  float64 `json:"percent_off"`
	AmountOff   float64 `json:"amount_off"`
	MaxUses     int     `json:"max_uses"`
	UsedCount   int     `gorm:"default:0" json:"used_count"`
	ExpiresAt   *time.Time `json:"expires_at"`
	Enabled     bool    `gorm:"default:true" json:"enabled"`
}

type Node struct {
	BaseModel
	Name         string  `gorm:"size:128;not null" json:"name"`
	Address      string  `gorm:"size:255" json:"address"`
	Port         int     `json:"port"`
	APIKey       string  `gorm:"size:128" json:"-"`
	Role         string  `gorm:"size:32;default:node" json:"role"`
	Status       string  `gorm:"size:32;default:offline" json:"status"`
	LastSeen     *time.Time `json:"last_seen"`
	CPU          float64 `json:"cpu"`
	RAM          float64 `json:"ram"`
	Disk         float64 `json:"disk"`
	Up           int64   `json:"up"`
	Down         int64   `json:"down"`
	XrayRunning  bool    `json:"xray_running"`
	TLSCert      string  `gorm:"type:text" json:"-"`
	TLSKey       string  `gorm:"type:text" json:"-"`
	CACert       string  `gorm:"type:text" json:"-"`
	Location     string  `gorm:"size:64" json:"location"`
	Enabled      bool    `gorm:"default:true" json:"enabled"`
}

type Certificate struct {
	BaseModel
	Domain       string `gorm:"uniqueIndex;size:255;not null" json:"domain"`
	Type         string `gorm:"size:32;default:letsencrypt" json:"type"`
	CertPath     string `gorm:"size:255" json:"cert_path"`
	KeyPath      string `gorm:"size:255" json:"key_path"`
	ChainPath    string `gorm:"size:255" json:"chain_path"`
	Issuer       string `gorm:"size:255" json:"issuer"`
	NotBefore    *time.Time `json:"not_before"`
	NotAfter     *time.Time `json:"not_after"`
	AutoRenew    bool   `gorm:"default:true" json:"auto_renew"`
	Provider     string `gorm:"size:64" json:"provider"`
	WebRoot      string `gorm:"size:255" json:"web_root"`
}

type Backup struct {
	BaseModel
	Path     string `gorm:"size:255" json:"path"`
	Size     int64  `json:"size"`
	Type     string `gorm:"size:32" json:"type"` // db, config, full
	SHA256   string `gorm:"size:64" json:"sha256"`
	Auto     bool   `json:"auto"`
}

type LogEntry struct {
	BaseModel
	Level    string `gorm:"size:16;index" json:"level"`
	Category string `gorm:"size:64;index" json:"category"`
	Message  string `gorm:"type:text" json:"message"`
	AdminID  uint   `gorm:"index" json:"admin_id"`
	IP       string `gorm:"size:64" json:"ip"`
}

type ActivityLog struct {
	BaseModel
	AdminID  uint   `gorm:"index" json:"admin_id"`
	Action   string `gorm:"size:128;index" json:"action"`
	Resource string `gorm:"size:128" json:"resource"`
	ResourceID uint `json:"resource_id"`
	Details  string `gorm:"type:text" json:"details"`
	IP       string `gorm:"size:64" json:"ip"`
}

type Notification struct {
	BaseModel
	Title    string `gorm:"size:255" json:"title"`
	Body     string `gorm:"type:text" json:"body"`
	Level    string `gorm:"size:32;default:info" json:"level"`
	Category string `gorm:"size:64" json:"category"`
	Read     bool   `gorm:"default:false" json:"read"`
	Link     string `gorm:"size:255" json:"link"`
}

type TelegramUser struct {
	BaseModel
	TGID      int64  `gorm:"uniqueIndex" json:"tg_id"`
	Username  string `gorm:"size:128" json:"username"`
	FirstName string `gorm:"size:128" json:"first_name"`
	LastName  string `gorm:"size:128" json:"last_name"`
	Language  string `gorm:"size:8" json:"language"`
	ClientID  uint   `gorm:"index" json:"client_id"`
	IsAdmin   bool   `gorm:"default:false" json:"is_admin"`
}

type BotSetting struct {
	BaseModel
	Key   string `gorm:"uniqueIndex;size:128;not null" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// Traffic stat for a client at a point in time (for charts)
type TrafficStat struct {
	BaseModel
	ClientID uint  `gorm:"index" json:"client_id"`
	Up       int64 `json:"up"`
	Down     int64 `json:"down"`
	Stamp    time.Time `gorm:"index" json:"stamp"`
}

type Outbound struct {
	BaseModel
	Tag            string `gorm:"size:128;uniqueIndex" json:"tag"`
	Protocol       string `gorm:"size:32;not null" json:"protocol"`
	Settings       string `gorm:"type:text" json:"settings"`
	StreamSettings string `gorm:"type:text" json:"stream_settings"`
	Remark         string `gorm:"size:255" json:"remark"`
	Enable         bool   `gorm:"default:true" json:"enable"`
}

type RoutingRule struct {
	BaseModel
	Type         string `gorm:"size:32;index" json:"type"`
	InboundTags  string `gorm:"type:text" json:"inbound_tags"`
	OutboundTag  string `gorm:"size:128;index" json:"outbound_tag"`
	Domain       string `gorm:"type:text" json:"domain"`
	IP           string `gorm:"type:text" json:"ip"`
	Port         string `gorm:"size:255" json:"port"`
	Protocol     string `gorm:"size:255" json:"protocol"`
	Network      string `gorm:"size:32" json:"network"`
	SourceIP     string `gorm:"size:255" json:"source_ip"`
	SourcePort   string `gorm:"size:255" json:"source_port"`
	Remark       string `gorm:"size:255" json:"remark"`
	Enable       bool   `gorm:"default:true" json:"enable"`
	Priority     int    `gorm:"default:0" json:"priority"`
}
