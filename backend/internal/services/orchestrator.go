package services

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/docker/docker/client"
	"github.com/rs/zerolog/log"

	imetrics "github.com/mailshieldai/eliot/backend/internal/metrics"
	"github.com/mailshieldai/eliot/backend/internal/models"
	"github.com/mailshieldai/eliot/backend/internal/store"
)

type ScanService struct {
	cli   *client.Client
	store store.ScanStore
}

func NewScanService(cli *client.Client, store store.ScanStore) *ScanService {
	return &ScanService{cli: cli, store: store}
}

func (s *ScanService) Close() {}

// StartScan keeps the legacy inline execution behavior for non-queue setups.
// For queued execution, prefer QueueService.SubmitScan which will call ExecuteScan from a worker.
func (s *ScanService) StartScan(ctx context.Context, id, target string, depth int) error {
	s.store.CreateScan(id, target)
	go s.ExecuteScan(ctx, id, target, depth)
	return nil
}

func (s *ScanService) GetScan(id string) (*models.Scan, bool) { return s.store.GetScan(id) }

func (s *ScanService) GetResults(id string) (*models.ScanResult, error) {
	sc, ok := s.store.GetScan(id)
	if !ok {
		return nil, errors.New("scan not found")
	}
	if sc.Status != models.ScanCompleted {
		if sc.Status == models.ScanFailed {
			return nil, fmt.Errorf("scan failed: %s", sc.Error)
		}
		return nil, errors.New("scan not completed yet")
	}
	res, ok := s.store.GetResult(id)
	if !ok {
		return nil, errors.New("results not found")
	}
	return res, nil
}

// Note: Public status transformation is provided by models.ToPublicStatus.

// ExecuteScan performs the full scanning workflow synchronously for a given scan id.
// It is safe to call from an async worker.
func (s *ScanService) ExecuteScan(ctx context.Context, id, target string, depth int) {
	overallStart := time.Now()
	update := func(status models.ScanStatus, progress int, errMsg string) {
		_, _ = s.store.UpdateScan(id, func(sc *models.Scan) {
			sc.Status = status
			if progress >= 0 {
				sc.Progress = progress
			}
			sc.Error = errMsg
		})
	}

	update(models.ScanPreparing, 5, "")
	name := "scan-" + id[:8]
	containerID, err := createKaliContainerFn(ctx, s.cli, name)
	if err != nil {
		log.Error().Err(err).Msg("failed creating kali container")
		imetrics.IncError("docker_create_container_failed")
		update(models.ScanFailed, 100, err.Error())
		imetrics.ObserveScan(time.Since(overallStart), false)
		return
	}
	imetrics.IncContainer()
	defer func() {
		// AutoRemove is true; nothing to do on exit.
		imetrics.DecContainer()
		// Record overall scan duration as success if status already Completed
		sc, ok := s.store.GetScan(id)
		if ok {
			imetrics.ObserveScan(time.Since(overallStart), sc.Status == models.ScanCompleted)
		}
	}()

	// Ensure core tools exist (Codex agent will drive them)
	if err := installToolsFn(ctx, s.cli, containerID); err != nil {
		log.Error().Err(err).Msg("failed installing tools")
		imetrics.IncError("docker_tool_install_failed")
		update(models.ScanFailed, 100, err.Error())
		return
	}

	update(models.ScanRunning, 20, "")

	// --- Codex CLI autonomous agent path ---
	// Copy the system prompt file into the container
	promptHostPath := "backend/ai/agent-system-prompt.md"
	promptBytes, rerr := os.ReadFile(promptHostPath)
	if rerr != nil {
		// Try repo root fallback
		promptBytes, rerr = os.ReadFile("ai/agent-system-prompt.md")
	}
	if rerr != nil {
		log.Error().Err(rerr).Msg("failed to read Codex agent prompt from repo")
		imetrics.IncError("codex_prompt_read_failed")
		update(models.ScanFailed, 100, rerr.Error())
		return
	}
	promptContainerPath := "/home/pentester/scans/agent-system-prompt.md"
	if err := copyBytesToContainer(ctx, s.cli, containerID, promptContainerPath, promptBytes, 0644); err != nil {
		log.Error().Err(err).Msg("failed to copy Codex prompt to container")
		imetrics.IncError("codex_prompt_copy_failed")
		update(models.ScanFailed, 100, err.Error())
		return
	}

	// Run the Codex agent inside Kali
	startCodex := time.Now()
	reportMD, codexLog, codexErr := runCodexAgentFn(ctx, s.cli, containerID, promptContainerPath, target, 15*time.Minute)
	codexDur := time.Since(startCodex).String()
	if codexErr != nil {
		log.Error().Err(codexErr).Msg("codex agent run failed")
		imetrics.IncError("codex_agent_failed")
	}
	trCodex := models.ToolResult{
		Tool:      "codex-cli",
		StartedAt: startCodex,
		EndedAt:   time.Now(),
		Success:   codexErr == nil,
		Output:    codexLog,
		Metadata:  map[string]any{"duration": codexDur},
	}
	update(models.ScanCollecting, 80, "")

	// Parse Codex report heuristically into vulnerabilities; also set summary to the report markdown
	vulns := parseCodexReport([]byte(reportMD))
	summary := reportMD

	res := &models.ScanResult{
		ID:              id,
		Target:          target,
		CompletedAt:     time.Now().UTC(),
		ToolResults:     []models.ToolResult{trCodex},
		Vulnerabilities: vulns,
		Summary:         summary,
		RawArtifacts: []models.Artifact{
			// Fetch Codex artifacts best-effort
			{Name: "codex-report.md", MimeType: "text/markdown", Content: mustCopy(s.cli, containerID, "/home/pentester/reports/codex-report.md")},
			{Name: "codex-log.txt", MimeType: "text/plain", Content: mustCopy(s.cli, containerID, "/home/pentester/reports/codex-log.txt")},
		},
	}
	s.store.PutResult(res)

	update(models.ScanCompleted, 100, "")
}

// Minimal Nmap XML structs (we parse only what we need)
type nmapRun struct {
	XMLName xml.Name   `xml:"nmaprun"`
	Hosts   []nmapHost `xml:"host"`
}

type nmapHost struct {
	Addresses []nmapAddr  `xml:"address"`
	Ports     []nmapPorts `xml:"ports"`
	OS        *nmapOS     `xml:"os"`
}

type nmapAddr struct {
	Addr     string `xml:"addr,attr"`
	AddrType string `xml:"addrtype,attr"`
}

type nmapPorts struct {
	Ports []nmapPort `xml:"port"`
}

type nmapPort struct {
	Protocol string       `xml:"protocol,attr"`
	PortID   int          `xml:"portid,attr"`
	Service  *nmapService `xml:"service"`
	State    *nmapState   `xml:"state"`
}

type nmapService struct {
	Name    string `xml:"name,attr"`
	Product string `xml:"product,attr"`
	Version string `xml:"version,attr"`
}
type nmapState struct {
	State  string `xml:"state,attr"`
	Reason string `xml:"reason,attr"`
}
type nmapOS struct {
	OSMatches []nmapOSMatch `xml:"osmatch"`
}
type nmapOSMatch struct {
	Name     string `xml:"name,attr"`
	Accuracy string `xml:"accuracy,attr"`
}

func parseNmap(xmlBytes []byte) []models.Vulnerability {
	if len(xmlBytes) == 0 {
		return nil
	}
	var run nmapRun
	if err := xml.Unmarshal(xmlBytes, &run); err != nil {
		return nil
	}
	vulns := make([]models.Vulnerability, 0, 16)
	for _, h := range run.Hosts {
		host := ""
		for _, a := range h.Addresses {
			if a.AddrType == "ipv4" || a.AddrType == "ipv6" {
				host = a.Addr
				break
			}
		}
		for _, ps := range h.Ports {
			for _, p := range ps.Ports {
				if p.State != nil && p.State.State != "open" {
					continue
				}
				desc := "Open port"
				svc := ""
				if p.Service != nil {
					svc = strings.TrimSpace(p.Service.Name + " " + p.Service.Product + " " + p.Service.Version)
				}
				vulns = append(vulns, models.Vulnerability{
					Title:            fmt.Sprintf("Open %s port %d", p.Protocol, p.PortID),
					Severity:         "info",
					Description:      strings.TrimSpace(desc + "; service: " + svc),
					AffectedResource: host,
				})
			}
		}
	}
	return vulns
}

func parseNikto(txt []byte) []models.Vulnerability {
	if len(txt) == 0 {
		return nil
	}
	lines := strings.Split(string(txt), "\n")
	vulns := make([]models.Vulnerability, 0, 16)
	for _, ln := range lines {
		line := strings.TrimSpace(ln)
		if line == "" || strings.HasPrefix(line, "-") || strings.HasPrefix(strings.ToLower(line), "nikto") {
			continue
		}
		// Crude heuristic: treat lines containing "OSVDB"/"CVE" or suspicious patterns as findings
		if strings.Contains(line, "OSVDB") || strings.Contains(strings.ToUpper(line), "CVE-") || strings.Contains(strings.ToLower(line), "vulnerable") || strings.Contains(strings.ToLower(line), "misconfiguration") {
			sev := "medium"
			if strings.Contains(strings.ToLower(line), "critical") {
				sev = "high"
			}
			vulns = append(vulns, models.Vulnerability{
				Title:       "Nikto finding",
				Severity:    sev,
				Description: line,
			})
		}
	}
	return vulns
}

// discoverHTTPURLs parses nmap XML to extract probable HTTP(S) endpoints.
func discoverHTTPURLs(nmapXML []byte, hostFallback string) []string {
	urls := []string{}
	var run nmapRun
	if err := xml.Unmarshal(nmapXML, &run); err != nil {
		return urls
	}
	host := hostFallback
	for _, h := range run.Hosts {
		for _, a := range h.Addresses {
			if a.AddrType == "ipv4" || a.AddrType == "ipv6" {
				host = a.Addr
				break
			}
		}
		for _, ps := range h.Ports {
			for _, p := range ps.Ports {
				if p.State != nil && p.State.State != "open" {
					continue
				}
				name := ""
				if p.Service != nil {
					name = strings.ToLower(p.Service.Name)
				}
				switch {
				case p.PortID == 443 || strings.Contains(name, "https"):
					urls = append(urls, fmt.Sprintf("https://%s:%d", host, p.PortID))
				case p.PortID == 80 || strings.Contains(name, "http"):
					urls = append(urls, fmt.Sprintf("http://%s:%d", host, p.PortID))
				}
			}
		}
	}
	// Dedup
	seen := map[string]struct{}{}
	out := []string{}
	for _, u := range urls {
		if _, ok := seen[u]; !ok {
			seen[u] = struct{}{}
			out = append(out, u)
		}
	}
	return out
}

// parseCodexReport is a best-effort heuristic to extract findings from the Codex agent's
// final markdown report. It looks for bullet lines mentioning a severity and a short title/desc.
func parseCodexReport(md []byte) []models.Vulnerability {
	if len(md) == 0 {
		return nil
	}
	lines := strings.Split(string(md), "\n")
	out := make([]models.Vulnerability, 0, 32)
	sevWords := []string{"critical", "high", "medium", "low", "info"}
	for _, ln := range lines {
		s := strings.TrimSpace(ln)
		if s == "" {
			continue
		}
		if !(strings.HasPrefix(s, "-") || strings.HasPrefix(s, "*")) {
			continue
		}
		low := strings.ToLower(s)
		sev := ""
		for _, w := range sevWords {
			if strings.Contains(low, w) {
				sev = w
				break
			}
		}
		if sev == "" {
			continue
		}
		// Extract title and description roughly after the severity token
		title := strings.TrimSpace(strings.TrimLeft(s, "-* "))
		// Remove common severity decorations like [High], (High), High:
		for _, w := range []string{"[", "]", "(", ")", ":"} {
			title = strings.ReplaceAll(title, w, " ")
		}
		title = strings.TrimSpace(title)
		out = append(out, models.Vulnerability{
			Title:       title,
			Severity:    sev,
			Description: s,
		})
	}
	return out
}

// mustCopy fetches a file from the container and returns bytes; on error returns empty slice.
func mustCopy(cli *client.Client, containerID, path string) []byte {
	b, _ := copySingleFileFromContainer(context.Background(), cli, containerID, path)
	return b
}
