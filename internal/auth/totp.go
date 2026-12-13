package auth

import (
	"encoding/base32"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

var _ = time.Now

// GenerateTOTPSecret creates a new TOTP secret and provisioning URL.
func GenerateTOTPSecret(account, issuer string) (secret, url string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
		Algorithm:   otp.AlgorithmSHA1,
		Digits:      otp.DigitsSix,
		Period:      30,
	})
	if err != nil {
		return "", "", err
	}
	// store as base32 raw secret
	secret = key.Secret()
	return secret, key.URL(), nil
}

// VerifyTOTP validates a 6-digit code against the secret.
func VerifyTOTP(secret, code string) bool {
	secret = strings.TrimSpace(strings.ToUpper(secret))
	code = strings.TrimSpace(code)
	if secret == "" || code == "" {
		return false
	}
	// ensure base32 padding is valid
	if _, err := base32.StdEncoding.DecodeString(secret); err != nil {
		// try padded
		pad := strings.Repeat("=", (8-len(secret)%8)%8)
		if _, err2 := base32.StdEncoding.DecodeString(secret + pad); err2 != nil {
			return false
		}
		secret = secret + pad
	}
	return totp.Validate(code, secret)
}

// Time window helper unused
var _ = time.Now
