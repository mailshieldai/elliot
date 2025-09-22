package handlers

import (
	"context"
	"os"
	"time"

	"github.com/docker/docker/client"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

// Health returns a simple consolidated status and dependency checks.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	deps := h.checkDeps()
	status := "ok"
	for _, v := range deps {
		if v != "ok" {
			status = "degraded"
			break
		}
	}
	return c.JSON(fiber.Map{
		"status":  status,
		"service": "pentest-backend",
		"deps":    deps,
	})
}

// Live always returns 200 when process is alive.
func (h *HealthHandler) Live(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// Ready probes essential dependencies and returns 200 only when ready.
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	deps := h.checkDeps()
	// Consider Redis (if configured) as essential; Docker is optional for read endpoints
	if deps["redis"] == "error" {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not-ready", "deps": deps})
	}
	return c.JSON(fiber.Map{"status": "ready", "deps": deps})
}

func (h *HealthHandler) checkDeps() map[string]string {
	out := map[string]string{"redis": "skipped", "docker": "skipped"}
	// Redis
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		rdb := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("REDIS_PASSWORD")})
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := rdb.Ping(ctx).Err(); err != nil {
			out["redis"] = "error"
		} else {
			out["redis"] = "ok"
		}
	}
	// Docker
	if os.Getenv("DOCKER_HOST") != "" || os.Getenv("KALI_IMAGE") != "" {
		if cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation()); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := cli.Ping(ctx); err == nil {
				out["docker"] = "ok"
			} else {
				out["docker"] = "error"
			}
		} else {
			out["docker"] = "error"
		}
	}
	return out
}
