package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/hibiken/asynq"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"

    "github.com/docker/docker/client"

    imetrics "github.com/mailshieldai/eliot/backend/internal/metrics"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "github.com/mailshieldai/eliot/backend/internal/services"
    "github.com/mailshieldai/eliot/backend/internal/store"
)

func main() {
    zerolog.TimeFieldFormat = time.RFC3339
    log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Kitchen})

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    if os.Getenv("REDIS_ADDR") == "" {
        log.Fatal().Msg("REDIS_ADDR must be set for worker")
    }

    // Docker client for scan execution
    dockerCli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
    if err != nil {
        log.Fatal().Err(err).Msg("failed to init docker client")
    }

    // Shared store: Redis required so API can read statuses/results
    rs, err := store.NewRedisStoreFromEnv()
    if err != nil {
        log.Fatal().Err(err).Msg("failed to init redis store")
    }

    // Scan service (Codex CLI agent drives scanning within Kali)
    scanSvc := services.NewScanService(dockerCli, rs)

    // Asynq server with 5 workers
    srv := services.NewAsynqServerFromEnv(5)
    mux := asynq.NewServeMux()
    services.RegisterHandlers(mux, scanSvc)

    // Metrics endpoint and background collectors
    metricsAddr := imetrics.MetricsAddr(":9091")
    go func() {
        muxHTTP := http.NewServeMux()
        muxHTTP.Handle("/metrics", promhttp.Handler())
        muxHTTP.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusOK)
            _, _ = w.Write([]byte(`{"status":"ok","service":"pentest-worker"}`))
        })
        if err := http.ListenAndServe(metricsAddr, muxHTTP); err != nil {
            log.Error().Err(err).Msg("metrics server error")
        }
    }()

    // Periodically update queue depth gauges
    qsvc, err := services.NewQueueServiceFromEnv(rs)
    if err == nil {
        go func() {
            t := time.NewTicker(10 * time.Second)
            defer t.Stop()
            for range t.C {
                if m, err := qsvc.Metrics(context.Background()); err == nil {
                    imetrics.SetQueueDepth("high", m.HighPending)
                    imetrics.SetQueueDepth("medium", m.MediumPending)
                    imetrics.SetQueueDepth("low", m.LowPending)
                }
            }
        }()
    } else {
        log.Warn().Err(err).Msg("queue metrics disabled (no redis)")
    }

    // Run server
    errCh := make(chan error, 1)
    go func() {
        log.Info().Msg("worker started (concurrency=5)")
        errCh <- srv.Run(mux)
    }()

    // graceful shutdown
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    select {
    case sig := <-sigCh:
        log.Info().Str("signal", sig.String()).Msg("shutting down worker")
        srv.Shutdown()
    case err := <-errCh:
        if err != nil {
            log.Error().Err(err).Msg("asynq server error")
        }
    }

    // allow inflight tasks to complete
    time.Sleep(2 * time.Second)
    _ = ctx
}
