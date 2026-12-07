package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestJWTSecretRequired(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	if err := ValidateJWTSecret(); err == nil {
		t.Fatal("expected ValidateJWTSecret to fail when JWT_SECRET is empty")
	}

	claims := TokenClaims{
		Username: "tester",
		Expiry:   time.Now().Add(time.Hour),
	}
	if _, err := GenerateToken(claims); err == nil {
		t.Fatal("expected GenerateToken to fail when JWT_SECRET is empty")
	}

	if _, err := ParseAndVerifyToken("abc.def"); err == nil {
		t.Fatal("expected ParseAndVerifyToken to fail when JWT_SECRET is empty")
	}

	t.Setenv("JWT_SECRET", "test-secret-key-for-unit-tests-only")
	if err := ValidateJWTSecret(); err != nil {
		t.Fatalf("expected ValidateJWTSecret to succeed, got: %v", err)
	}

	tok, err := GenerateToken(claims)
	if err != nil {
		t.Fatalf("expected GenerateToken to succeed, got: %v", err)
	}

	parsed, err := ParseAndVerifyToken(tok)
	if err != nil {
		t.Fatalf("expected ParseAndVerifyToken to succeed, got: %v", err)
	}
	if parsed.Username != "tester" {
		t.Fatalf("expected username tester, got %q", parsed.Username)
	}
}

func TestCORSMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(CORSMiddleware())
		r.GET("/ping", func(c *gin.Context) {
			c.String(http.StatusOK, "pong")
		})
		return r
	}

	t.Run("rejects arbitrary origin when ALLOWED_ORIGINS is empty", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", "")
		r := newRouter()

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected no Access-Control-Allow-Origin, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("expected no Access-Control-Allow-Credentials, got %q", got)
		}
	})

	t.Run("rejects untrusted origin when ALLOWED_ORIGINS is configured", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", "https://app.selada.id, http://localhost:3001")
		r := newRouter()

		req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
		req.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for disallowed preflight, got %d", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected no Access-Control-Allow-Origin, got %q", got)
		}
	})

	t.Run("allows configured origin with credentials", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", "https://app.selada.id, http://localhost:3001")
		r := newRouter()

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "http://localhost:3001")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3001" {
			t.Fatalf("expected allowed origin, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Fatalf("expected Allow-Credentials=true, got %q", got)
		}
		if got := w.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("expected Vary=Origin, got %q", got)
		}
	})

	t.Run("wildcard never sets Allow-Credentials true", func(t *testing.T) {
		t.Setenv("ALLOWED_ORIGINS", "*")
		r := newRouter()

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://any.example")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("expected *, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("expected no Allow-Credentials with wildcard, got %q", got)
		}
	})
}

func TestLoginRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/api/login", LoginRateLimitMiddleware(3, time.Minute), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/login", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i+1, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	req.RemoteAddr = "192.0.2.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("4th attempt: expected 429, got %d", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
}
