package middleware

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	keyfunc "github.com/MicahParks/keyfunc/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

// NewClerkJWTMiddlewareFromEnv returns a Fiber handler that validates Clerk JWTs via JWKS.
// If AUTH_DISABLED=true, the middleware becomes a passthrough (for local dev only).
func NewClerkJWTMiddlewareFromEnv() (fiber.Handler, error) {
	if strings.ToLower(os.Getenv("AUTH_DISABLED")) == "true" {
		log.Warn().Msg("AUTH_DISABLED=true: authentication bypassed (local dev mode)")
		return func(c *fiber.Ctx) error { return c.Next() }, nil
	}

	jwksURL := os.Getenv("CLERK_JWKS_URL")
	issuer := os.Getenv("CLERK_ISSUER")
	audience := os.Getenv("CLERK_AUDIENCE")
	if jwksURL == "" || issuer == "" || audience == "" {
		return func(c *fiber.Ctx) error { return fiber.NewError(http.StatusUnauthorized, "auth not configured") }, errors.New("missing clerk env configuration")
	}

	// JWKS loader with background refresh
	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{RefreshErrorHandler: func(err error) {
		log.Error().Err(err).Msg("jwks refresh error")
	}, RefreshInterval: 30 * time.Minute, RefreshTimeout: 10 * time.Second})
	if err != nil {
		return nil, err
	}

	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" || !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			return fiber.NewError(http.StatusUnauthorized, "missing bearer token")
		}
		tokenStr := strings.TrimSpace(auth[len("Bearer "):])
		token, err := jwt.Parse(tokenStr, jwks.Keyfunc, jwt.WithAudience(audience), jwt.WithIssuer(issuer), jwt.WithValidMethods([]string{"RS256"}))
		if err != nil || !token.Valid {
			return fiber.NewError(http.StatusUnauthorized, "invalid token")
		}
		// pass user id if present
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if sub, ok := claims["sub"].(string); ok {
				c.Locals("userId", sub)
			}
		}
		return c.Next()
	}, nil
}

// NewWorkOSJWTMiddlewareFromEnv validates WorkOS AuthKit access tokens using JWKS.
// Expected env:
//
//	WORKOS_JWKS_URL: optional; defaults to https://api.workos.com/sso/jwks/{WORKOS_CLIENT_ID}
//	WORKOS_ISSUER:   defaults to https://api.workos.com/
//	WORKOS_AUDIENCE: optional; defaults to WORKOS_CLIENT_ID
//	AUTH_DISABLED:   if true, bypasses auth (local dev only)
func NewWorkOSJWTMiddlewareFromEnv() (fiber.Handler, error) {
	if strings.ToLower(os.Getenv("AUTH_DISABLED")) == "true" {
		log.Warn().Msg("AUTH_DISABLED=true: authentication bypassed (local dev mode)")
		return func(c *fiber.Ctx) error { return c.Next() }, nil
	}

	clientID := os.Getenv("WORKOS_CLIENT_ID")
	jwksURL := os.Getenv("WORKOS_JWKS_URL")
	if jwksURL == "" && clientID != "" {
		jwksURL = "https://api.workos.com/sso/jwks/" + clientID
	}
	issuer := os.Getenv("WORKOS_ISSUER")
	if issuer == "" {
		issuer = "https://api.workos.com/"
	}
	audience := os.Getenv("WORKOS_AUDIENCE")
	if audience == "" {
		audience = clientID
	}

	if jwksURL == "" || issuer == "" || audience == "" {
		return func(c *fiber.Ctx) error { return fiber.NewError(http.StatusUnauthorized, "auth not configured") }, errors.New("missing workos env configuration")
	}

	// JWKS loader with background refresh
	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{RefreshErrorHandler: func(err error) {
		log.Error().Err(err).Msg("jwks refresh error")
	}, RefreshInterval: 30 * time.Minute, RefreshTimeout: 10 * time.Second})
	if err != nil {
		return nil, err
	}

	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" || !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			return fiber.NewError(http.StatusUnauthorized, "missing bearer token")
		}
		tokenStr := strings.TrimSpace(auth[len("Bearer "):])
		token, err := jwt.Parse(tokenStr, jwks.Keyfunc, jwt.WithAudience(audience), jwt.WithIssuer(issuer), jwt.WithValidMethods([]string{"RS256"}))
		if err != nil || !token.Valid {
			return fiber.NewError(http.StatusUnauthorized, "invalid token")
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if sub, ok := claims["sub"].(string); ok {
				c.Locals("userId", sub)
			}
		}
		return c.Next()
	}, nil
}
