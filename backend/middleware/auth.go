package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// TokenClaims represents the payload of our custom secure token
type TokenClaims struct {
	Username   string    `json:"username"`
	Nama       string    `json:"nama"`
	Cabang     string    `json:"cabang"`
	BranchName string    `json:"branch_name"`
	FkUser     string    `json:"fk_user"`
	IDJabatan  int       `json:"id_jabatan,omitempty"`
	KdJabatan  string    `json:kd_jabatan,omitempty`
	NmJabatan  string    `json:"nm_jabatan,omitempty"`
	Expiry     time.Time `json:"expiry"`
}

func getSecret() ([]byte, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		return nil, errors.New("JWT_SECRET environment variable is not set")
	}
	return []byte(secret), nil
}

// ValidateJWTSecret ensures JWT_SECRET is configured before serving requests.
func ValidateJWTSecret() error {
	_, err := getSecret()
	return err
}

// GenerateToken creates a signed token string for a user session
func GenerateToken(claims TokenClaims) (string, error) {
	secret, err := getSecret()
	if err != nil {
		return "", err
	}

	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	// Base64 encode the claims
	payloadEncoded := base64.RawURLEncoding.EncodeToString(claimsBytes)

	// Sign the encoded claims with HMAC-SHA256
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(payloadEncoded))
	signature := h.Sum(nil)
	signatureEncoded := base64.RawURLEncoding.EncodeToString(signature)

	// Combine as token: payload.signature
	token := payloadEncoded + "." + signatureEncoded
	return token, nil
}

// ParseAndVerifyToken verifies the token signature and returns claims if valid
func ParseAndVerifyToken(tokenStr string) (*TokenClaims, error) {
	secret, err := getSecret()
	if err != nil {
		return nil, err
	}

	parts := strings.Split(tokenStr, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}

	payloadEncoded := parts[0]
	signatureEncoded := parts[1]

	// Recalculate signature
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(payloadEncoded))
	expectedSignature := h.Sum(nil)
	expectedSignatureEncoded := base64.RawURLEncoding.EncodeToString(expectedSignature)

	// Constant-time comparison to prevent timing attacks (SonarQube compliance)
	if !hmac.Equal([]byte(signatureEncoded), []byte(expectedSignatureEncoded)) {
		return nil, errors.New("invalid token signature")
	}

	// Decode claims
	claimsBytes, err := base64.RawURLEncoding.DecodeString(payloadEncoded)
	if err != nil {
		return nil, err
	}

	var claims TokenClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return nil, err
	}

	// Verify expiration
	if time.Now().After(claims.Expiry) {
		return nil, errors.New("token expired")
	}

	return &claims, nil
}

// AuthMiddleware intercepts requests and checks for a valid Bearer token
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be Bearer <token>"})
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := ParseAndVerifyToken(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// Store user data in Gin context for controllers
		c.Set("username", claims.Username)
		c.Set("nama", claims.Nama)
		c.Set("cabang", claims.Cabang)
		c.Set("branch_name", claims.BranchName)
		c.Set("fk_user", claims.FkUser)
		c.Set("id_jabatan", claims.IDJabatan)
		c.Set("kd_jabatan", claims.KdJabatan)
		c.Set("nm_jabatan", claims.NmJabatan)

		c.Next()
	}
}
