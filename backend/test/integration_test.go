package test

import (
    "context"
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "github.com/docker/docker/client"
    "github.com/gofiber/fiber/v2"

    "github.com/mailshieldai/eliot/backend/internal/handlers"
    "github.com/mailshieldai/eliot/backend/internal/middleware"
    "github.com/mailshieldai/eliot/backend/internal/security"
    "github.com/mailshieldai/eliot/backend/internal/services"
    "github.com/mailshieldai/eliot/backend/internal/store"
)

// end-to-end scan workflow with mocked docker exec calls
func Test_Integration_ScanWorkflow(t *testing.T) {
    t.Setenv("AUTH_DISABLED", "true")
    os.Setenv("AUTH_DISABLED", "true")

    // Mock Docker exec helpers to avoid real containers
    services.SetExecHooks(
        func(_ context.Context, _ *client.Client, name string) (string, error) { return "mock-container", nil },
        func(_ context.Context, _ *client.Client, _ string) error { return nil },
        nil,
        nil,
    )
    // Mock Codex agent run to return a short markdown report with two findings
    services.SetCodexExecHook(func(_ context.Context, _ *client.Client, _ string, _ string, _ string, _ time.Duration) (string, string, error) {
        report := "# PenTest Report\n\n- High: Outdated server header reveals version\n- Medium: Directory listing enabled on /assets\n"
        log := "[codex] mock run"
        return report, log, nil
    })

    // Dependencies
    st := store.NewMemoryStore()
    // Dummy client (won't be used due to mocks)
    cli := &client.Client{}
    svc := services.NewScanService(cli, st)

    // Build the API app similar to main
    app := fiber.New(fiber.Config{
        AppName:               "EliotSec Test API",
        DisableStartupMessage: true,
        ErrorHandler:          middleware.FiberErrorHandler,
        ReadTimeout:           30 * time.Second,
        WriteTimeout:          30 * time.Second,
    })
    app.Use(security.SecurityHeaders())

    api := app.Group("/api")
    api.Get("/health", handlers.NewHealthHandler().Health)

    scans := handlers.NewScanHandler(svc)
    scan := api.Group("/scan")
    // auth is bypassed via AUTH_DISABLED
    scan.Post("/", scans.StartScan)
    scan.Get(":id/status", security.ValidateIDParam("id"), scans.GetScanStatus)
    scan.Get(":id/results", security.ValidateIDParam("id"), scans.GetScanResults)

    // Start a scan
    body := map[string]any{"target": "example.com", "depth": 1}
    payload, _ := json.Marshal(body)
    req := httptest.NewRequest(http.MethodPost, "/api/scan", bytes.NewReader(payload))
    req.Header.Set("Content-Type", "application/json")
    resp, err := app.Test(req, -1)
    if err != nil { t.Fatalf("start scan error: %v", err) }
    if resp.StatusCode != http.StatusAccepted { t.Fatalf("expected 202, got %d", resp.StatusCode) }
    if resp.Header.Get("X-Content-Type-Options") == "" { t.Fatalf("missing security headers in response") }

    var start struct{ ID string `json:"id"` }
    if err := json.NewDecoder(resp.Body).Decode(&start); err != nil { t.Fatalf("decode: %v", err) }
    if start.ID == "" { t.Fatalf("missing id in start response") }

    // Poll until completed
    deadline := time.Now().Add(3 * time.Second)
    for {
        req2 := httptest.NewRequest(http.MethodGet, "/api/scan/"+start.ID+"/status", nil)
        res2, err := app.Test(req2, -1)
        if err != nil { t.Fatalf("status error: %v", err) }
        if res2.StatusCode != http.StatusOK { t.Fatalf("status code: %d", res2.StatusCode) }
        var status struct{ Status string `json:"status"`; Progress int `json:"progress"` }
        if err := json.NewDecoder(res2.Body).Decode(&status); err != nil { t.Fatalf("decode status: %v", err) }
        if status.Status == "completed" && status.Progress == 100 { break }
        if time.Now().After(deadline) { t.Fatalf("timeout waiting for completion: %+v", status) }
        time.Sleep(50 * time.Millisecond)
    }

    // Fetch results
    req3 := httptest.NewRequest(http.MethodGet, "/api/scan/"+start.ID+"/results", nil)
    res3, err := app.Test(req3, -1)
    if err != nil { t.Fatalf("results error: %v", err) }
    if res3.StatusCode != http.StatusOK { t.Fatalf("expected 200 results, got %d", res3.StatusCode) }
    var results struct {
        ID       string `json:"id"`
        Target   string `json:"target"`
        Summary  string `json:"summary"`
        ToolResults []struct{ Tool string `json:"tool"`; Success bool `json:"success"` } `json:"toolResults"`
        Vulnerabilities []struct{ Title string `json:"title"` } `json:"vulnerabilities"`
    }
    if err := json.NewDecoder(res3.Body).Decode(&results); err != nil {
        t.Fatalf("decode results: %v", err)
    }
    if results.ID != start.ID { t.Fatalf("id mismatch") }
    if len(results.ToolResults) < 1 { t.Fatalf("expected >=1 tool result") }
    if len(results.Vulnerabilities) == 0 { t.Fatalf("expected some vulnerabilities parsed") }
}
