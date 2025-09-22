package models

import "time"

type ScanStatus string

const (
    ScanQueued     ScanStatus = "queued"
    ScanPreparing  ScanStatus = "preparing"
    ScanRunning    ScanStatus = "running"
    ScanCollecting ScanStatus = "collecting"
    ScanCompleted  ScanStatus = "completed"
    ScanFailed     ScanStatus = "failed"
)

type Scan struct {
    ID        string     `json:"id"`
    Target    string     `json:"target"`
    Status    ScanStatus `json:"status"`
    Progress  int        `json:"progress"` // 0-100
    CreatedAt time.Time  `json:"createdAt"`
    UpdatedAt time.Time  `json:"updatedAt"`
    Error     string     `json:"error,omitempty"`
}

type ScanPublicStatus struct {
    ID        string     `json:"id"`
    Target    string     `json:"target"`
    Status    ScanStatus `json:"status"`
    Progress  int        `json:"progress"`
    CreatedAt time.Time  `json:"createdAt"`
    UpdatedAt time.Time  `json:"updatedAt"`
    Error     string     `json:"error,omitempty"`
}

type ScanResult struct {
    ID              string          `json:"id"`
    Target          string          `json:"target"`
    CompletedAt     time.Time       `json:"completedAt"`
    ToolResults     []ToolResult    `json:"toolResults"`
    Vulnerabilities []Vulnerability `json:"vulnerabilities"`
    Summary         string          `json:"summary"`
    RawArtifacts    []Artifact      `json:"rawArtifacts"`
}

type ToolResult struct {
    Tool      string    `json:"tool"`
    StartedAt time.Time `json:"startedAt"`
    EndedAt   time.Time `json:"endedAt"`
    Success   bool      `json:"success"`
    Output    string    `json:"output"`
    Metadata  map[string]any `json:"metadata,omitempty"`
}

type Vulnerability struct {
    Title            string   `json:"title"`
    Severity         string   `json:"severity"` // info, low, medium, high, critical
    Description      string   `json:"description"`
    AffectedResource string   `json:"affectedResource"`
    CWE              string   `json:"cwe,omitempty"`
    CVE              string   `json:"cve,omitempty"`
    CVSS             float64  `json:"cvss,omitempty"`
    Evidence         string   `json:"evidence,omitempty"`
    Remediation      string   `json:"remediation,omitempty"`
    References       []string `json:"references,omitempty"`
}

type Artifact struct {
    Name     string `json:"name"`
    MimeType string `json:"mimeType"`
    Content  []byte `json:"content"`
}

func ToPublicStatus(sc *Scan) *ScanPublicStatus {
    if sc == nil { return nil }
    return &ScanPublicStatus{
        ID:        sc.ID,
        Target:    sc.Target,
        Status:    sc.Status,
        Progress:  sc.Progress,
        CreatedAt: sc.CreatedAt,
        UpdatedAt: sc.UpdatedAt,
        Error:     sc.Error,
    }
}
