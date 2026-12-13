package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aquapanel/aquapanel/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	secret []byte
	ttl    time.Duration
}

func New(db *gorm.DB, secret string, ttlSeconds int) *Service {
	if ttlSeconds <= 0 {
		ttlSeconds = 86400
	}
	return &Service{db: db, secret: []byte(secret), ttl: time.Duration(ttlSeconds) * time.Second}
}

type Claims struct {
	AdminID  uint   `json:"aid"`
	Username string `json:"usr"`
	Role     string `json:"rol"`
	jwt.RegisteredClaims
}

func (s *Service) Login(username, password, totpCode string) (*models.Admin, string, error) {
	var admin models.Admin
	if err := s.db.Where("username = ?", username).First(&admin).Error; err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	if admin.TOTPEnabled {
		if totpCode == "" {
			return &admin, "", ErrTOTPRequired
		}
		if !VerifyTOTP(admin.TOTPSecret, totpCode) {
			return nil, "", fmt.Errorf("invalid TOTP code")
		}
	}
	token, err := s.issue(&admin)
	if err != nil {
		return nil, "", err
	}
	now := time.Now()
	admin.LastLogin = &now
	s.db.Model(&admin).Updates(map[string]any{"last_login": now})
	return &admin, token, nil
}

func (s *Service) issue(a *models.Admin) (string, error) {
	claims := Claims{
		AdminID:  a.ID,
		Username: a.Username,
		Role:     a.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   a.Username,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.secret)
}

func (s *Service) Verify(tokenStr string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected method")
		}
		return s.secret, nil
	})
	if err != nil || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	c, ok := tok.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return c, nil
}

func (s *Service) CreateSession(adminID uint, ip, ua string) (string, error) {
	tok := uuid.NewString() + uuid.NewString()
	exp := time.Now().Add(s.ttl)
	sess := models.Session{AdminID: adminID, Token: tok, IP: ip, UserAgent: ua, ExpiresAt: exp}
	if err := s.db.Create(&sess).Error; err != nil {
		return "", err
	}
	return tok, nil
}

func (s *Service) ChangePassword(adminID uint, oldPw, newPw string) error {
	var a models.Admin
	if err := s.db.First(&a, adminID).Error; err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(oldPw)); err != nil {
		return errors.New("old password incorrect")
	}
	if len(newPw) < 6 {
		return errors.New("password too short")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(newPw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(&a).Update("password_hash", string(h)).Error
}

func (s *Service) ListAdmins() ([]models.Admin, error) {
	var a []models.Admin
	err := s.db.Find(&a).Error
	return a, err
}

func (s *Service) CreateAdmin(username, password, email, role string) (*models.Admin, error) {
	if strings.TrimSpace(username) == "" || len(password) < 6 {
		return nil, errors.New("invalid input")
	}
	h, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	a := models.Admin{Username: username, PasswordHash: string(h), Email: email, Role: role}
	if role == "" {
		a.Role = "admin"
	}
	if err := s.db.Create(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Service) DeleteAdmin(id uint) error {
	var a models.Admin
	if err := s.db.First(&a, id).Error; err != nil {
		return err
	}
	if a.Role == "superadmin" {
		var cnt int64
		s.db.Model(&models.Admin{}).Where("role = ?", "superadmin").Count(&cnt)
		if cnt <= 1 {
			return errors.New("cannot delete the last superadmin")
		}
	}
	return s.db.Delete(&a).Error
}

var ErrTOTPRequired = errors.New("totp_required")
