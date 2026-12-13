package migrations

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/aquapanel/aquapanel/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var allModels = []interface{}{
	&models.Admin{}, &models.Session{}, &models.APIKey{}, &models.Setting{},
	&models.Inbound{}, &models.InboundTLS{}, &models.Reality{}, &models.Transport{},
	&models.StreamSettings{}, &models.Sniffing{}, &models.Allocate{},
	&models.Client{}, &models.OnlineIP{}, &models.SubscriptionTemplate{},
	&models.Package{}, &models.Order{}, &models.Payment{}, &models.DiscountCode{},
	&models.Node{}, &models.Certificate{}, &models.Backup{}, &models.LogEntry{},
	&models.ActivityLog{}, &models.Notification{}, &models.TelegramUser{},
	&models.BotSetting{}, &models.TrafficStat{},
}

func Run(db *gorm.DB) error {
	if err := db.AutoMigrate(allModels...); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	return nil
}

func SeedIfEmpty(db *gorm.DB) {
	var adminCount int64
	db.Model(&models.Admin{}).Count(&adminCount)
	if adminCount > 0 {
		return
	}
	// default admin: admin / admin (must change)
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	admin := models.Admin{
		Username:     "admin",
		PasswordHash: string(hash),
		Email:        "",
		Role:         "superadmin",
	}
	if err := db.Create(&admin).Error; err != nil {
		fmt.Println("seed admin error:", err)
		return
	}
	// default settings
	defaults := map[string]struct{ Value, Type string }{
		"app.name":              {"AquaPanel", "string"},
		"app.theme":             {"dark", "string"},
		"app.brand_color":       {"#00E5D4", "string"},
		"app.brand_secondary":   {"#00B8D9", "string"},
		"app.brand_accent":      {"#18F0C8", "string"},
		"app.subtitle":          {"Next-generation Xray management", "string"},
		"subscription.title":    {"AquaPanel Subscription", "string"},
		"subscription.brand":    {"AquaPanel", "string"},
		"subscription.support":  {"https://t.me/your_support", "string"},
		"subscription.update_interval": {"24", "int"},
		"subscription.path":     {"/s", "string"},
		"subscription.announce": {"", "string"},
		"telegram.enabled":      {"false", "bool"},
		"telegram.token":        {"", "string"},
		"telegram.admin_ids":    {"", "string"},
		"payment.methods":       {`["card","manual"]`, "json"},
		"payment.card_info":     {"", "string"},
		"security.rate_limit":   {"60", "int"},
		"security.session_ttl":  {"86400", "int"},
		"backup.auto":           {"false", "bool"},
		"backup.interval_hours": {"24", "int"},
		"backup.keep":           {"7", "int"},
		"xray.log_level":        {"warning", "string"},
		"xray.api_port":         {"10085", "int"},
		"xray.api_inbound_tag":  {"api", "string"},
	}
	for k, v := range defaults {
		db.Create(&models.Setting{Key: k, Value: v.Value, Type: v.Type})
	}
	// default subscription templates
	for _, t := range defaultTemplates() {
		db.Create(&t)
	}
	fmt.Println("database seeded with default admin (admin/admin) and settings")
}

func defaultTemplates() []models.SubscriptionTemplate {
	return []models.SubscriptionTemplate{
		{Name: "Default Raw", Format: "raw", IsDefault: true, IsBuiltin: true,
			BrandName: "AquaPanel", Title: "AquaPanel Subscription",
			ProfileName: "{{email}}", Description: "AquaPanel VPN subscription",
			UpdateInterval: 24, SupportURL: "https://t.me/your_support"},
		{Name: "Clash (Mihomo)", Format: "clash", IsBuiltin: true,
			BrandName: "AquaPanel", Title: "AquaPanel Clash",
			ProfileName: "AquaPanel", Description: "Clash/Mihomo compatible subscription",
			UpdateInterval: 24, SupportURL: "https://t.me/your_support"},
		{Name: "V2Ray JSON", Format: "json", IsBuiltin: true,
			BrandName: "AquaPanel", Title: "AquaPanel JSON",
			ProfileName: "AquaPanel", Description: "V2Ray JSON subscription",
			UpdateInterval: 24, SupportURL: "https://t.me/your_support"},
	}
}

// GenToken generates a random hex token
func GenToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
