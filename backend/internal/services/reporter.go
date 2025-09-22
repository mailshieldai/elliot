package services

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "html/template"
    "os"
    "os/exec"
    "path/filepath"
    "sort"
    "strings"
    "time"

    "github.com/rs/zerolog/log"

    "github.com/mailshieldai/eliot/backend/internal/models"
)

type Reporter struct {
    tpl *template.Template
}

func NewReporter() *Reporter {
    // simple HTML template; production setups can replace with branded templates
    const tpl = `<!doctype html>
<html><head><meta charset="utf-8"><title>PenTest Report - {{.Target}}</title>
<style>body{font-family:system-ui,-apple-system,Segoe UI,Roboto,Ubuntu,Helvetica,Arial,sans-serif;margin:2rem;}
h1,h2{margin-top:1.2rem} table{border-collapse:collapse;width:100%} th,td{border:1px solid #ddd;padding:.5rem} .sev-high{color:#b10000}.sev-medium{color:#a65f00}.sev-low{color:#5e5e5e}.sev-critical{color:#7a0000;font-weight:bold}
</style></head><body>
<h1>Security Assessment Report</h1>
<p><strong>Target:</strong> {{.Target}}<br><strong>Completed:</strong> {{.CompletedAt}}</p>
<h2>Executive Summary</h2>
<p>{{.ExecutiveSummary}}</p>
<h2>Risk Matrix</h2>
<p>{{.RiskMatrixSummary}}</p>
<h2>Findings ({{len .Findings}})</h2>
<table><thead><tr><th>#</th><th>Severity</th><th>CVSS</th><th>Title</th><th>Description</th><th>Resource</th></tr></thead><tbody>
{{range $i, $f := .Findings}}<tr><td>{{$i}}</td><td class="sev-{{lower $f.Severity}}">{{$f.Severity}}</td><td>{{printf "%.1f" $f.CVSS}}</td><td>{{$f.Title}}</td><td>{{clip $f.Description 500}}</td><td>{{$f.AffectedResource}}</td></tr>{{end}}
</tbody></table>
<h2>Remediation</h2>
<ul>{{range .Remediation}}<li>{{.}}</li>{{end}}</ul>
</body></html>`
    funcs := template.FuncMap{
        "lower": strings.ToLower,
        "clip": func(s string, n int) string { if len(s) <= n { return s }; return s[:n] + "…" },
    }
    return &Reporter{tpl: template.Must(template.New("report").Funcs(funcs).Parse(tpl))}
}

type reportModel struct {
    Target            string
    CompletedAt       string
    ExecutiveSummary  string
    RiskMatrixSummary string
    Findings          []models.Vulnerability
    Remediation       []string
}

// Generate builds an HTML report string. Use SavePDF for PDF output if tooling exists.
func (r *Reporter) Generate(ctx context.Context, sr *models.ScanResult) (string, error) {
    if sr == nil { return "", fmt.Errorf("nil scan result") }

    // Prepare summary
    execSumm := strings.TrimSpace(sr.Summary)

    // Risk matrix (very simple tally by severity)
    sevCount := map[string]int{"critical":0, "high":0, "medium":0, "low":0, "info":0}
    for _, f := range sr.Vulnerabilities { sevCount[strings.ToLower(f.Severity)]++ }
    riskSummary := fmt.Sprintf("Critical:%d High:%d Medium:%d Low:%d Info:%d", sevCount["critical"], sevCount["high"], sevCount["medium"], sevCount["low"], sevCount["info"])

    // Sort findings by severity desc and attach CVSS estimates
    findings := make([]models.Vulnerability, len(sr.Vulnerabilities))
    copy(findings, sr.Vulnerabilities)
    for i := range findings {
        if findings[i].CVSS == 0 {
            findings[i].CVSS = estimateCVSS(findings[i].Severity)
        }
    }
    sort.SliceStable(findings, func(i, j int) bool {
        rank := func(s string) int { switch strings.ToLower(s){case "critical":return 4;case "high":return 3;case "medium":return 2;case "low":return 1;default:return 0} }
        return rank(findings[i].Severity) > rank(findings[j].Severity)
    })

    // Remediation aggregation (top N)
    rem := dedupe(remediationsFor(findings))

    m := reportModel{
        Target:            sr.Target,
        CompletedAt:       sr.CompletedAt.Format(time.RFC3339),
        ExecutiveSummary:  execSumm,
        RiskMatrixSummary: riskSummary,
        Findings:          findings,
        Remediation:       rem,
    }
    var buf bytes.Buffer
    if err := r.tpl.Execute(&buf, m); err != nil { return "", err }
    return buf.String(), nil
}

// SavePDF persists the report either as HTML (.html) or, if a system converter
// is available (wkhtmltopdf, chromium), as PDF at the provided path.
// If the path ends with .pdf we attempt conversion; otherwise HTML is written.
func (r *Reporter) SavePDF(html string, outPath string) error {
    if strings.HasSuffix(strings.ToLower(outPath), ".pdf") {
        tmp := strings.TrimSuffix(outPath, filepath.Ext(outPath)) + ".html"
        if err := os.WriteFile(tmp, []byte(html), 0644); err != nil { return err }
        // Try converters in order
        cmds := [][]string{
            {"wkhtmltopdf", tmp, outPath},
            {"chromium", "--headless", "--disable-gpu", "--print-to-pdf=" + outPath, tmp},
            {"google-chrome", "--headless", "--disable-gpu", "--print-to-pdf=" + outPath, tmp},
        }
        for _, c := range cmds {
            if _, err := exec.LookPath(c[0]); err == nil {
                if err := exec.Command(c[0], c[1:]...).Run(); err == nil {
                    _ = os.Remove(tmp)
                    return nil
                }
            }
        }
        // Fallback: keep HTML alongside requested PDF name
        log.Warn().Msg("no PDF converter found; writing HTML instead")
        return os.WriteFile(strings.TrimSuffix(outPath, filepath.Ext(outPath))+".html", []byte(html), 0644)
    }
    return os.WriteFile(outPath, []byte(html), 0644)
}

func remediationsFor(fs []models.Vulnerability) []string {
    out := make([]string, 0, 16)
    for _, f := range fs {
        if f.Remediation != "" { out = append(out, f.Remediation) }
    }
    if len(out) == 0 {
        out = []string{
            "Patch and update affected services to latest secure versions.",
            "Harden service configurations and disable unnecessary features.",
            "Enforce HTTPS with modern TLS configuration and HSTS.",
            "Implement strong authentication and rate limiting on sensitive endpoints.",
            "Add monitoring and alerting for suspicious activity.",
        }
    }
    return out
}

func dedupe(ss []string) []string {
    seen := map[string]struct{}{}
    out := []string{}
    for _, s := range ss {
        k := strings.ToLower(strings.TrimSpace(s))
        if k == "" { continue }
        if _, ok := seen[k]; ok { continue }
        seen[k] = struct{}{}
        out = append(out, s)
    }
    return out
}

// estimateCVSS provides a coarse mapping from severity label to a representative CVSS base score.
func estimateCVSS(sev string) float64 {
    switch strings.ToLower(strings.TrimSpace(sev)) {
    case "critical":
        return 9.8
    case "high":
        return 7.5
    case "medium":
        return 5.0
    case "low":
        return 3.1
    default:
        return 0.0
    }
}

// SaveJSON writes the scan result JSON to a file (pretty-printed),
// estimating CVSS for any findings where it is not populated.
func (r *Reporter) SaveJSON(sr *models.ScanResult, outPath string) error {
    if sr == nil { return fmt.Errorf("nil scan result") }
    // shallow copy to avoid mutating original
    cp := *sr
    cp.Vulnerabilities = make([]models.Vulnerability, len(sr.Vulnerabilities))
    copy(cp.Vulnerabilities, sr.Vulnerabilities)
    for i := range cp.Vulnerabilities {
        if cp.Vulnerabilities[i].CVSS == 0 {
            cp.Vulnerabilities[i].CVSS = estimateCVSS(cp.Vulnerabilities[i].Severity)
        }
    }
    b, err := json.MarshalIndent(cp, "", "  ")
    if err != nil { return err }
    return os.WriteFile(outPath, b, 0644)
}
