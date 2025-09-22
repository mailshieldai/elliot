package services

import (
    "context"
    "testing"

    "github.com/mailshieldai/eliot/backend/internal/models"
)

func TestDedupe(t *testing.T) {
    in := []string{"A", "a", "B", "b ", "A"}
    out := dedupe(in)
    if len(out) != 2 { t.Fatalf("expected 2 unique, got %d: %#v", len(out), out) }
}

func TestGenerateReport(t *testing.T) {
    r := NewReporter()
    sr := &models.ScanResult{
        ID: "id", Target: "example.com",
        Vulnerabilities: []models.Vulnerability{{Title: "Open port", Severity: "info", Description: "desc", AffectedResource: "1.2.3.4"}},
    }
    html, err := r.Generate(context.Background(), sr)
    if err != nil { t.Fatalf("generate error: %v", err) }
    if len(html) == 0 { t.Fatalf("empty html") }
}
