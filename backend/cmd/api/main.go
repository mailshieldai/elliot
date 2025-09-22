package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/docker/docker/client"

	"github.com/mailshieldai/eliot/backend/internal/handlers"
	imetrics "github.com/mailshieldai/eliot/backend/internal/metrics"
	"github.com/mailshieldai/eliot/backend/internal/middleware"
	"github.com/mailshieldai/eliot/backend/internal/security"
	"github.com/mailshieldai/eliot/backend/internal/services"
	"github.com/mailshieldai/eliot/backend/internal/store"
)

func main() {
	// Structured logger
	zerolog.TimeFieldFormat = time.RFC3339
	if isDev() {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Kitchen})
	}

	// Root context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Init Docker client
	dockerCli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init docker client")
	}

	// Store: prefer Redis if configured, else fall back to in-memory for dev.
	var scanStore store.ScanStore
	if os.Getenv("REDIS_ADDR") != "" {
		if rs, err := store.NewRedisStoreFromEnv(); err == nil {
			log.Info().Msg("using Redis store")
			scanStore = rs
		} else {
			log.Warn().Err(err).Msg("redis unavailable, falling back to memory store")
			scanStore = store.NewMemoryStore()
		}
	} else {
		scanStore = store.NewMemoryStore()
	}

	// Scan service (Codex CLI agent handles AI within Kali; no API keys needed)
	scanSvc := services.NewScanService(dockerCli, scanStore)

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "MailShieldAI PenTest API",
		ErrorHandler: middleware.FiberErrorHandler,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  90 * time.Second,
	})

	// Middlewares
	// Structured request logging + Prometheus metrics
	app.Use(imetrics.LoggingAndMetrics())
	// Optional dev request log lines
	if isDev() {
		app.Use(logger.New())
	}
	app.Use(security.SecurityHeaders())
	app.Use(security.RequestValidation(2 * 1024 * 1024)) // 2 MiB max body for API JSON

	// CORS
	allowOrigins := os.Getenv("CORS_ALLOW_ORIGINS")
	if allowOrigins == "" {
		allowOrigins = "http://localhost:3000,http://localhost:8080"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,OPTIONS",
	}))

	// Rate limiting
	app.Use(limiter.New(limiter.Config{
		Max:        60,              // 60 req per window
		Expiration: 1 * time.Minute, // per minute
		Next: func(c *fiber.Ctx) bool { // bypass health
			p := string(c.Path())
			return strings.HasPrefix(p, "/api/health") || p == "/metrics"
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{"error": "rate limit exceeded"})
		},
	}))

	// Routes
	api := app.Group("/api")

	// Health (public)
	health := handlers.NewHealthHandler()
	api.Get("/health", health.Health)
	api.Get("/health/live", health.Live)
	api.Get("/health/ready", health.Ready)

	// Prometheus metrics (public)
	app.Get("/metrics", imetrics.Handler())

	// Auth middleware (WorkOS AuthKit)
	authMw, err := middleware.NewWorkOSJWTMiddlewareFromEnv()
	if err != nil {
		log.Warn().Err(err).Msg("auth middleware degraded: dev mode or env incomplete")
	}

	// Scan endpoints (protected)
	// Optional queue client (if REDIS configured)
	var queueSvc *services.QueueService
	if os.Getenv("REDIS_ADDR") != "" {
		if q, err := services.NewQueueServiceFromEnv(scanStore); err == nil {
			queueSvc = q
			log.Info().Msg("queue client initialized")
		} else {
			log.Warn().Err(err).Msg("failed to init queue client; continuing without queue")
		}
	}

	scans := handlers.NewScanHandler(scanSvc)
	if queueSvc != nil {
		scans = scans.WithQueue(queueSvc)
	}
	// Reporter for HTML/PDF/JSON exports
	rep := services.NewReporter()
	scans = scans.WithReporter(rep)
	scanGroup := api.Group("/scan")
	scanGroup.Use(authMw)
	scanGroup.Post("/", scans.StartScan)
	scanGroup.Get(":id/status", security.ValidateIDParam("id"), scans.GetScanStatus)
	scanGroup.Get(":id/results", security.ValidateIDParam("id"), scans.GetScanResults)
	scanGroup.Get(":id/report", security.ValidateIDParam("id"), scans.GetScanReport)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srvErrCh := make(chan error, 1)
	go func() {
		log.Info().Msgf("API listening on http://localhost:%s", port)
		srvErrCh <- app.Listen(":" + port)
	}()

	// Graceful shutdown on signal or listen error
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Info().Str("signal", sig.String()).Msg("shutting down")
	case err := <-srvErrCh:
		if err != nil {
			log.Error().Err(err).Msg("server error")
		}
	}

	shutdownCtx, cancel2 := context.WithTimeout(ctx, 15*time.Second)
	defer cancel2()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("fiber shutdown error")
	}

	// Stop background tasks and cleanup
	scanSvc.Close()

	log.Info().Msg("shutdown complete")
}

func isDev() bool {
	return strings.ToLower(os.Getenv("ENV")) != "prod" && strings.ToLower(os.Getenv("ENV")) != "production"
}
