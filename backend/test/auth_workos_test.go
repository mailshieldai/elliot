package test

import (
    "crypto/rand"
    "crypto/rsa"
    "crypto/sha256"
    "encoding/base64"
    "encoding/json"
    "math/big"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"

    "github.com/mailshieldai/eliot/backend/internal/middleware"
)

// Minimal integration test to verify WorkOS JWT middleware accepts a properly signed token via JWKS
func Test_WorkOSJWTMiddleware_AcceptsValidToken(t *testing.T) {
    t.Setenv("AUTH_DISABLED", "false")

    // 1) Generate ephemeral RSA keypair
    priv, err := rsa.GenerateKey(rand.Reader, 2048)
    if err != nil { t.Fatalf("rsa.GenerateKey: %v", err) }
    pub := priv.PublicKey

    // 2) Build JWKS JSON with single RSA key
    // kid can be any unique string; use thumbprint-like value for stability
    kidBytes := sha256.Sum256(pub.N.Bytes())
    kid := base64.RawURLEncoding.EncodeToString(kidBytes[:8])
    n := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
    // exponent as base64url big-endian
    eBig := big.NewInt(int64(pub.E))
    e := base64.RawURLEncoding.EncodeToString(eBig.Bytes())
    jwks := struct { Keys []map[string]string `json:"keys"` }{
        Keys: []map[string]string{{
            "kty": "RSA",
            "use": "sig",
            "alg": "RS256",
            "kid": kid,
            "n":   n,
            "e":   e,
        }},
    }

    // 3) Serve JWKS from an httptest server
    jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        _ = json.NewEncoder(w).Encode(jwks)
    }))
    defer jwksSrv.Close()

    // 4) Configure env for middleware
    os.Setenv("WORKOS_CLIENT_ID", "client_test")
    os.Setenv("WORKOS_JWKS_URL", jwksSrv.URL)
    os.Setenv("WORKOS_ISSUER", "https://api.workos.com/")
    os.Setenv("WORKOS_AUDIENCE", "client_test")

    // 5) Create a signed JWT
    claims := jwt.MapClaims{
        "iss": "https://api.workos.com/",
        "aud": "client_test",
        "sub": "user_123",
        "iat": time.Now().Unix(),
        "exp": time.Now().Add(5 * time.Minute).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
    token.Header["kid"] = kid
    signed, err := token.SignedString(priv)
    if err != nil { t.Fatalf("sign: %v", err) }

    // 6) Build a tiny Fiber app with the middleware
    mw, err := middleware.NewWorkOSJWTMiddlewareFromEnv()
    if err != nil { t.Fatalf("middleware init: %v", err) }
    app := fiber.New()
    app.Get("/api/protected", mw, func(c fiber.Ctx) error {
        uid := c.Locals("userId")
        if uid == nil { t.Fatalf("userId not set in context") }
        return c.JSON(map[string]any{"userId": uid})
    })

    // 7) Issue request with Authorization header
    req := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
    req.Header.Set("Authorization", "Bearer "+signed)
    res, err := app.Test(req, -1)
    if err != nil { t.Fatalf("request error: %v", err) }
    if res.StatusCode != http.StatusOK { t.Fatalf("expected 200, got %d", res.StatusCode) }
}

