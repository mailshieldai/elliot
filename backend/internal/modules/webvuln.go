package modules

import (
    "archive/tar"
    "bytes"
    "context"
    "fmt"
    "io"
    "strings"

    "github.com/docker/docker/api/types"
    "github.com/docker/docker/client"
)

type WebFinding struct {
    Title       string
    Severity    string // info|low|medium|high|critical
    Description string
    Evidence    string
    References  []string
}

type WebScanOptions struct {
    URL string
}

type WebScanResult struct {
    URL      string
    Findings []WebFinding
    Tech     []string // simple stack detection hints
}

// RunWebVulnScan integrates nikto, dirb, gobuster best-effort and infers OWASP Top-10 relevant findings heuristically.
func RunWebVulnScan(ctx context.Context, cli *client.Client, containerID string, opt WebScanOptions) (*WebScanResult, error) {
    r := &WebScanResult{URL: opt.URL}

    // 0) Fetch homepage HTML for heuristics
    htmlOut := "/tmp/root.html"
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "curl -skL --max-time 20 --connect-timeout 5 '" + opt.URL + "' -o " + htmlOut + " || true"}, nil)
    var homeHTML []byte
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, htmlOut); err == nil { homeHTML = b }

    // 1) nikto
    nikOut := "/tmp/nikto.txt"
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "nikto -host '" + opt.URL + "' -output " + nikOut}, nil)
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, nikOut); err == nil {
        r.Findings = append(r.Findings, parseNiktoFindings(b)...)}

    // 2) dirb (wordlist presence assumed in image)
    dirbOut := "/tmp/dirb.txt"
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "dirb '" + opt.URL + "' /usr/share/wordlists/dirb/common.txt -o " + dirbOut + " || true"}, nil)
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, dirbOut); err == nil {
        r.Findings = append(r.Findings, parseDirbFindings(b)...) }

    // 3) gobuster (directories)
    gobOut := "/tmp/gobuster.txt"
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "gobuster dir -u '" + opt.URL + "' -w /usr/share/wordlists/dirb/common.txt -o " + gobOut + " || true"}, nil)
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, gobOut); err == nil {
        r.Findings = append(r.Findings, parseGobusterFindings(b)...) }

    // Technology hints via headers
    hdrOut := "/tmp/headers.txt"
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "curl -sk -D - '" + opt.URL + "' -o /dev/null | tee " + hdrOut}, nil)
    var hdrBytes []byte
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, hdrOut); err == nil {
        hdrBytes = b
        r.Tech = append(r.Tech, inferTechFromHeaders(string(b))...)
        // OWASP Top 10 style header checks
        r.Findings = append(r.Findings, checkSecurityHeaders(string(b))...)
    }

    // SSL/TLS analysis (very light) using openssl s_client
    if strings.HasPrefix(opt.URL, "https://") {
        tlsOut := "/tmp/tls.txt"
        host := strings.TrimPrefix(opt.URL, "https://")
        host = strings.TrimSuffix(host, "/")
        _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "echo | openssl s_client -servername '" + host + "' -connect '" + host + ":443' 2>/dev/null | openssl x509 -noout -text > " + tlsOut + " || true"}, nil)
        if b, err := copySingleFileFromContainer(ctx, cli, containerID, tlsOut); err == nil {
            r.Findings = append(r.Findings, analyzeTLS(string(b))...)
        }
    }

    // 4) WordPress-specific scan (wpscan) if fingerprint hints WP
    if isWordPress(homeHTML, string(hdrBytes)) {
        wpOut := "/tmp/wpscan.txt"
        // Avoid update prompts; quick non-intrusive checks
        _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "wpscan --url '" + opt.URL + "' --no-update --random-user-agent --format cli-no-color -o " + wpOut + " || true"}, nil)
        if b, err := copySingleFileFromContainer(ctx, cli, containerID, wpOut); err == nil {
            r.Findings = append(r.Findings, parseWPScanFindings(b)...) }
    }

    // 5) Quick SQL injection probe with sqlmap (best-effort, low risk)
    sqlOut := "/tmp/sqlmap.txt"
    // Use short timeout and smart heuristics
    _, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "sqlmap -u '" + opt.URL + "' --batch --smart --crawl=1 --timeout=15 --retries=1 --fresh-queries --output-dir=/tmp/sqlmapout > " + sqlOut + " 2>&1 || true"}, nil)
    if b, err := copySingleFileFromContainer(ctx, cli, containerID, sqlOut); err == nil {
        r.Findings = append(r.Findings, parseSQLMapFindings(b)...) }

    return r, nil
}

func parseNiktoFindings(b []byte) []WebFinding {
    out := make([]WebFinding, 0, 16)
    for _, ln := range strings.Split(string(b), "\n") {
        s := strings.TrimSpace(ln)
        if s == "" || strings.HasPrefix(strings.ToLower(s), "nikto") { continue }
        if strings.Contains(strings.ToLower(s), "cve-") || strings.Contains(strings.ToLower(s), "vulnerable") || strings.Contains(strings.ToLower(s), "misconfiguration") {
            sev := "medium"
            if strings.Contains(strings.ToLower(s), "critical") { sev = "high" }
            out = append(out, WebFinding{Title: "Nikto finding", Severity: sev, Description: s})
        }
    }
    return out
}

func parseDirbFindings(b []byte) []WebFinding {
    out := make([]WebFinding, 0, 16)
    for _, ln := range strings.Split(string(b), "\n") {
        s := strings.TrimSpace(ln)
        if strings.HasPrefix(s, "+ ") { // dir discovered
            parts := strings.SplitN(s, " ", 2)
            if len(parts) == 2 { out = append(out, WebFinding{Title: "Exposed path", Severity: "low", Description: parts[1]}) }
        }
    }
    return out
}

func parseGobusterFindings(b []byte) []WebFinding {
    out := make([]WebFinding, 0, 16)
    for _, ln := range strings.Split(string(b), "\n") {
        s := strings.TrimSpace(ln)
        if strings.HasPrefix(s, "/") {
            out = append(out, WebFinding{Title: "Discovered endpoint", Severity: "info", Description: s})
        }
    }
    return out
}

func inferTechFromHeaders(h string) []string {
    tech := []string{}
    ls := strings.ToLower(h)
    if strings.Contains(ls, "x-powered-by:") {
        if strings.Contains(ls, "php") { tech = append(tech, "PHP") }
        if strings.Contains(ls, "express") { tech = append(tech, "Node/Express") }
        if strings.Contains(ls, "asp.net") { tech = append(tech, ".NET") }
    }
    if strings.Contains(ls, "server:") {
        if strings.Contains(ls, "nginx") { tech = append(tech, "nginx") }
        if strings.Contains(ls, "apache") { tech = append(tech, "Apache") }
        if strings.Contains(ls, "iis") { tech = append(tech, "IIS") }
    }
    return tech
}

func analyzeTLS(text string) []WebFinding {
    // very light heuristics (placeholder); real TLS analysis would parse params
    out := []WebFinding{}
    if !strings.Contains(strings.ToLower(text), "sha256") {
        out = append(out, WebFinding{Title: "Weak certificate signature?", Severity: "low", Description: "Certificate missing SHA-256 mention"})
    }
    if strings.Contains(strings.ToLower(text), "signature algorithm: sha1") {
        out = append(out, WebFinding{Title: "Deprecated SHA1 signature", Severity: "high", Description: "Certificate uses SHA1"})
    }
    return out
}

func checkSecurityHeaders(hdr string) []WebFinding {
    out := []WebFinding{}
    l := strings.ToLower(hdr)
    // Missing CSP
    if !strings.Contains(l, "content-security-policy:") {
        out = append(out, WebFinding{Title: "Missing Content-Security-Policy", Severity: "medium", Description: "CSP header not set"})
    }
    // Missing HSTS (if HTTPS)
    if strings.Contains(l, "https/") && !strings.Contains(l, "strict-transport-security:") {
        out = append(out, WebFinding{Title: "Missing HSTS", Severity: "low", Description: "Strict-Transport-Security header not set"})
    }
    if !strings.Contains(l, "x-content-type-options: nosniff") {
        out = append(out, WebFinding{Title: "Missing X-Content-Type-Options", Severity: "low", Description: "nosniff not set"})
    }
    if !strings.Contains(l, "x-frame-options:") && !strings.Contains(l, "content-security-policy: frame-ancestors") {
        out = append(out, WebFinding{Title: "Clickjacking risk", Severity: "low", Description: "No X-Frame-Options or CSP frame-ancestors"})
    }
    if !strings.Contains(l, "referrer-policy:") {
        out = append(out, WebFinding{Title: "Missing Referrer-Policy", Severity: "low", Description: "Referrer-Policy header not set"})
    }
    return out
}

func isWordPress(html []byte, hdr string) bool {
    ls := strings.ToLower(string(html)) + "\n" + strings.ToLower(hdr)
    if strings.Contains(ls, "/wp-content/") || strings.Contains(ls, "x-powered-by: wordpress") || strings.Contains(ls, "wp-json") {
        return true
    }
    return false
}

func parseWPScanFindings(b []byte) []WebFinding {
    out := []WebFinding{}
    lines := strings.Split(string(b), "\n")
    for _, ln := range lines {
        s := strings.TrimSpace(ln)
        if s == "" { continue }
        if strings.Contains(strings.ToLower(s), "vulnerability found") || strings.Contains(strings.ToLower(s), "[vuln]") || strings.Contains(strings.ToLower(s), "cve-") {
            sev := "medium"
            if strings.Contains(strings.ToLower(s), "critical") || strings.Contains(strings.ToLower(s), "high") { sev = "high" }
            out = append(out, WebFinding{Title: "WordPress vulnerability", Severity: sev, Description: s})
        }
    }
    return out
}

func parseSQLMapFindings(b []byte) []WebFinding {
    out := []WebFinding{}
    ls := strings.ToLower(string(b))
    if strings.Contains(ls, "is vulnerable. the payload") || strings.Contains(ls, "sql injection vulnerability") || strings.Contains(ls, "parameter is vulnerable") {
        out = append(out, WebFinding{Title: "Potential SQL Injection", Severity: "high", Description: "sqlmap reported injectable parameter", Evidence: clip(string(b), 500)})
    } else if strings.Contains(ls, "heuristic (basic) test showed that") {
        out = append(out, WebFinding{Title: "Possible SQL Injection", Severity: "medium", Description: "sqlmap heuristic indicated possible injection"})
    }
    return out
}

// small helper
func clip(s string, n int) string {
    if len(s) <= n { return s }
    return s[:n] + "…"
}

// local helpers copied (kept minimal)
func runExec(ctx context.Context, cli *client.Client, containerID string, cmd []string, env []string) (stdout string, stderr string, exitCode int, err error) {
    exec, err := cli.ContainerExecCreate(ctx, containerID, types.ExecConfig{AttachStderr: true, AttachStdout: true, Env: env, Cmd: cmd})
    if err != nil { return "", "", -1, err }
    att, err := cli.ContainerExecAttach(ctx, exec.ID, types.ExecStartCheck{})
    if err != nil { return "", "", -1, err }
    defer att.Close()
    var outBuf bytes.Buffer
    if _, err := io.Copy(&outBuf, att.Reader); err != nil { return "", "", -1, err }
    inspect, err := cli.ContainerExecInspect(ctx, exec.ID)
    if err != nil { return outBuf.String(), "", -1, err }
    return outBuf.String(), "", inspect.ExitCode, nil
}

func copySingleFileFromContainer(ctx context.Context, cli *client.Client, containerID, path string) ([]byte, error) {
    rc, _, err := cli.CopyFromContainer(ctx, containerID, path)
    if err != nil { return nil, err }
    defer rc.Close()
    tr := tar.NewReader(rc)
    for {
        hdr, err := tr.Next()
        if err == io.EOF { break }
        if err != nil { return nil, err }
        if hdr.FileInfo().IsDir() { continue }
        var buf bytes.Buffer
        if _, err := io.Copy(&buf, tr); err != nil { return nil, err }
        return buf.Bytes(), nil
    }
    return nil, nil
}
