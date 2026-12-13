package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aquapanel/aquapanel/internal/auth"
	"github.com/aquapanel/aquapanel/internal/logger"
	"github.com/gin-gonic/gin"
)

func Auth(svc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		claims, err := svc.Verify(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("admin_id", claims.AdminID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func extractToken(c *gin.Context) string {
	authz := c.GetHeader("Authorization")
	if strings.HasPrefix(authz, "Bearer ") {
		return strings.TrimPrefix(authz, "Bearer ")
	}
	// also accept API key
	if key := c.GetHeader("X-API-Key"); key != "" {
		return key
	}
	if t, err := c.Cookie("aqua_token"); err == nil && t != "" {
		return t
	}
	return ""
}

func Logger(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		log.Infof("%s %s %d %s %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency, c.ClientIP())
	}
}

type rateLimiter struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	limit int
	win   time.Duration
}

var rl = &rateLimiter{hits: map[string][]time.Time{}, limit: 120, win: time.Minute}

func RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		rl.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-rl.win)
		hits := rl.hits[ip]
		// prune
		fresh := hits[:0]
		for _, h := range hits {
			if h.After(cutoff) {
				fresh = append(fresh, h)
			}
		}
		if len(fresh) >= rl.limit {
			rl.mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		fresh = append(fresh, now)
		rl.hits[ip] = fresh
		rl.mu.Unlock()
		c.Next()
	}
}

// RequireRole enforces a minimum role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, _ := c.Get("role")
		if fmtRole(r) != role && fmtRole(r) != "superadmin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func fmtRole(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
