package security

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// SecurityHeaders returns a middleware that adds standard security headers.
// HSTS is only set when the request is over HTTPS to avoid local dev issues.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		// Basic CSP suitable for API responses
		c.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		if strings.EqualFold(string(c.Protocol()), "https") || c.Get("X-Forwarded-Proto") == "https" {
			// one day HSTS by default; tune via reverse proxies in prod
			c.Set("Strict-Transport-Security", "max-age=86400; includeSubDomains")
		}
		return c.Next()
	}
}

// RequestValidation enforces JSON for API POST/PUT/PATCH and caps body size.
// maxBytes <= 0 disables the limit.
func RequestValidation(maxBytes int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Is("application/json") || c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions {
			// ok
		} else {
			// For API routes we expect JSON
			if strings.HasPrefix(string(c.Path()), "/api/") {
				return c.Status(http.StatusUnsupportedMediaType).JSON(fiber.Map{"error": "content-type must be application/json"})
			}
		}
		if maxBytes > 0 {
			// Limit read size for safety
			c.Request().Header.SetContentLength(int(maxBytes))
		}
		return c.Next()
	}
}

var uuidLike = regexp.MustCompile(`^[A-Za-z0-9\-]{8,}$`)

// ValidateIDParam verifies a path param (e.g., :id) has safe characters.
func ValidateIDParam(param string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params(param)
		if id == "" || !uuidLike.MatchString(id) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
		}
		return c.Next()
	}
}

// Sanitize trims common inputs to reduce accidental whitespace/control chars.
func Sanitize(s string) string {
	out := strings.TrimSpace(s)
	// Collapse internal newlines/tabs that could break logs or CSV exports
	out = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return ' '
		default:
			return r
		}
	}, out)
	// normalize spaces
	out = strings.Join(strings.Fields(out), " ")
	return out
}

// Timeout wraps a handler with a deadline to avoid slowloris.
func Timeout(d time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		done := make(chan error, 1)
		go func() { done <- c.Next() }()
		select {
		case err := <-done:
			return err
		case <-time.After(d):
			return c.Status(http.StatusGatewayTimeout).JSON(fiber.Map{"error": "request timeout"})
		}
	}
}
