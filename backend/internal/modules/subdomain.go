package modules

import (
    "archive/tar"
    "bytes"
    "context"
    "encoding/json"
    "io"
    "net"
    "sort"
    "strings"
    "time"

    "github.com/docker/docker/api/types"
    "github.com/docker/docker/client"
    "github.com/rs/zerolog/log"
)

// ProgressFn allows callers to track per-technique progress updates.
// name examples: "amass", "sublist3r", "ct", "validate".
type ProgressFn func(name string, pct int)

type SubdomainResult struct {
    Domain     string
    Subdomains []string
}

// EnumerateSubdomains runs multiple techniques in a Kali container and returns a
// deduplicated & validated set of discovered subdomains.
func EnumerateSubdomains(ctx context.Context, cli *client.Client, containerID, domain string, progress ProgressFn) (*SubdomainResult, error) {
    if progress == nil { progress = func(string, int) {} }
    all := make(map[string]struct{})

    // 1) amass passive (JSON)
    progress("amass", 5)
    amassOut := "/tmp/amass.json"
    cmd1 := []string{"bash", "-lc", "amass enum -passive -d " + domain + " -json " + amassOut}
    if _, _, code, err := runExec(ctx, cli, containerID, cmd1, nil); err == nil && code == 0 {
        if b, err := copySingleFileFromContainer(ctx, cli, containerID, amassOut); err == nil {
            dec := json.NewDecoder(bytes.NewReader(b))
            for dec.More() {
                var row struct{ Name string `json:"name"` }
                if err := dec.Decode(&row); err == nil && row.Name != "" && strings.HasSuffix(row.Name, domain) {
                    all[strings.ToLower(row.Name)] = struct{}{}
                }
            }
        }
    } else {
        log.Warn().Err(err).Int("code", code).Msg("amass failed")
    }
    progress("amass", 35)

    // 2) sublist3r (text)
    subOut := "/tmp/slist.txt"
    cmd2 := []string{"bash", "-lc", "sublist3r -d " + domain + " -o " + subOut}
    if _, _, code, err := runExec(ctx, cli, containerID, cmd2, nil); err == nil && code == 0 {
        if b, err := copySingleFileFromContainer(ctx, cli, containerID, subOut); err == nil {
            for _, ln := range strings.Split(string(b), "\n") {
                s := strings.TrimSpace(ln)
                if s == "" || strings.HasPrefix(s, "#") { continue }
                if strings.HasSuffix(strings.ToLower(s), strings.ToLower(domain)) {
                    all[strings.ToLower(s)] = struct{}{}
                }
            }
        }
    } else {
        log.Warn().Err(err).Int("code", code).Msg("sublist3r failed")
    }
    progress("sublist3r", 65)

    // 3) Certificate transparency via crt.sh (best-effort)
    ctOut := "/tmp/ct.json"
    cmd3 := []string{"bash", "-lc", "curl -s 'https://crt.sh/?q=%25." + domain + "&output=json' -o " + ctOut}
    if _, _, code, err := runExec(ctx, cli, containerID, cmd3, nil); err == nil && code == 0 {
        if b, err := copySingleFileFromContainer(ctx, cli, containerID, ctOut); err == nil && len(b) > 0 {
            var rows []map[string]any
            if err := json.Unmarshal(b, &rows); err == nil {
                for _, r := range rows {
                    if n, ok := r["name_value"].(string); ok {
                        for _, part := range strings.Split(n, "\n") {
                            s := strings.TrimSpace(strings.ToLower(part))
                            s = strings.TrimPrefix(s, "*.")
                            if s != "" && strings.HasSuffix(s, strings.ToLower(domain)) {
                                all[s] = struct{}{}
                            }
                        }
                    }
                }
            }
        }
    }
    progress("ct", 85)

    // 4) validate via DNS A/AAAA lookup
    subs := make([]string, 0, len(all))
    for s := range all { subs = append(subs, s) }
    sort.Strings(subs)
    valid := make([]string, 0, len(subs))
    for i, s := range subs {
        ctx2, cancel := context.WithTimeout(ctx, 2*time.Second)
        addrs, err := net.DefaultResolver.LookupHost(ctx2, s)
        cancel()
        if err == nil && len(addrs) > 0 {
            valid = append(valid, s)
        }
        if i%10 == 0 {
            pct := 85 + (i*15)/maxInt(len(subs), 1)
            if pct > 99 { pct = 99 }
            progress("validate", pct)
        }
    }
    progress("validate", 100)
    return &SubdomainResult{Domain: domain, Subdomains: valid}, nil
}

// runExec and copySingleFileFromContainer are lightweight copies of helpers used
// elsewhere to avoid exporting internals.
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

func maxInt(a, b int) int { if a > b { return a } ; return b }

