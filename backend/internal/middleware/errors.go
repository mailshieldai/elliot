package middleware

import (
    "errors"
    "net/http"

    "github.com/gofiber/fiber/v2"
    "github.com/rs/zerolog/log"

    imetrics "github.com/mailshieldai/eliot/backend/internal/metrics"
)

// FiberErrorHandler provides consistent JSON errors and increments error metrics.
func FiberErrorHandler(c *fiber.Ctx, err error) error {
    // Default 500
    code := http.StatusInternalServerError
    msg := http.StatusText(code)

    var fe *fiber.Error
    if errors.As(err, &fe) {
        code = fe.Code
        if fe.Message != "" {
            msg = fe.Message
        }
    } else if err != nil && err.Error() != "" {
        msg = err.Error()
    }

    // Correlate request id if present
    rid, _ := c.Locals("request_id").(string)

    // Increment error metric by class
    et := "http_client_error"
    if code >= 500 {
        et = "http_server_error"
    }
    imetrics.IncError(et)

    // Structured log
    log.Error().
        Str("rid", rid).
        Int("status", code).
        Str("path", string(c.Path())).
        Msg(msg)

    return c.Status(code).JSON(fiber.Map{"error": msg, "requestId": rid})
}
