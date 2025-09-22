package services

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

    "github.com/docker/docker/api/types"
    "github.com/docker/docker/api/types/container"
    "github.com/docker/docker/api/types/filters"
    "github.com/docker/docker/api/types/mount"
    "github.com/docker/docker/api/types/strslice"
    "github.com/docker/docker/api/types/image"
    "github.com/docker/docker/client"
)

// Default image if env var is not set.
const defaultKaliImage = "mailshieldai/kali-pt:latest"

func getKaliImage() string {
	if v := os.Getenv("KALI_IMAGE"); v != "" {
		return v
	}
	return defaultKaliImage
}

// Note: We rely on *client.Client directly instead of a custom interface

// Injectable function variables for tests (overridden in *_test.go as needed).
var (
	createKaliContainerFn = createKaliContainer
	installToolsFn        = installTools
	runNmapFn             = runNmap
	runNiktoFn            = runNikto
	runMasscanFn          = runMasscan
	runNmapPortsFn        = runNmapWithPorts
	runCodexAgentFn       = runCodexAgent
)

// SetExecHooks allows tests to override docker exec helpers.
// Pass nil to keep the current implementation for any function.
func SetExecHooks(
	createFn func(ctx context.Context, cli *client.Client, name string) (string, error),
	installFn func(ctx context.Context, cli *client.Client, containerID string) error,
	nmapFn func(ctx context.Context, cli *client.Client, containerID, target string) ([]byte, string, error),
	niktoFn func(ctx context.Context, cli *client.Client, containerID, target string) ([]byte, string, error),
) {
	if createFn != nil {
		createKaliContainerFn = createFn
	}
	if installFn != nil {
		installToolsFn = installFn
	}
	if nmapFn != nil {
		runNmapFn = nmapFn
	}
	if niktoFn != nil {
		runNiktoFn = niktoFn
	}
}

// SetCodexExecHook allows tests to override the Codex agent runner.
func SetCodexExecHook(fn func(ctx context.Context, cli *client.Client, containerID, promptPath, target string, timeout time.Duration) (string, string, error)) {
	if fn != nil {
		runCodexAgentFn = fn
	}
}

// ensureImage pulls the Kali image if not present locally.
func ensureImage(ctx context.Context, cli *client.Client, imageRef string) error {
    imgs, err := cli.ImageList(ctx, image.ListOptions{Filters: filters.NewArgs(filters.Arg("reference", imageRef))})
    if err != nil {
        return err
    }
    if len(imgs) > 0 {
        return nil
    }
    rc, err := cli.ImagePull(ctx, imageRef, image.PullOptions{})
    if err != nil {
        return err
    }
    defer rc.Close()
    io.Copy(io.Discard, rc)
    return nil
}

// runExec runs a command in an existing container and waits for completion.
func runExec(ctx context.Context, cli *client.Client, containerID string, cmd []string, env []string) (stdout string, stderr string, exitCode int, err error) {
	exec, err := cli.ContainerExecCreate(ctx, containerID, types.ExecConfig{
		AttachStderr: true,
		AttachStdout: true,
		Env:          env,
		Cmd:          cmd,
	})
	if err != nil {
		return "", "", -1, err
	}
	att, err := cli.ContainerExecAttach(ctx, exec.ID, types.ExecStartCheck{})
	if err != nil {
		return "", "", -1, err
	}
	defer att.Close()
	var outBuf, errBuf bytes.Buffer
	// The stream is multiplexed (Docker attach). Use stdcopy to separate.
	if _, err := io.Copy(&outBuf, att.Reader); err != nil {
		return "", "", -1, err
	}
	inspect, err := cli.ContainerExecInspect(ctx, exec.ID)
	if err != nil {
		return outBuf.String(), errBuf.String(), -1, err
	}
	return outBuf.String(), errBuf.String(), inspect.ExitCode, nil
}

// copyBytesToContainer writes a single file to the container at the given absolute path.
// The path's parent directory must already exist inside the container.
func copyBytesToContainer(ctx context.Context, cli *client.Client, containerID, absPath string, data []byte, mode int64) error {
	if mode == 0 {
		mode = 0644
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{
		Name:    absPath,
		Mode:    mode,
		Size:    int64(len(data)),
		ModTime: time.Now(),
	}); err != nil {
		return err
	}
	if _, err := tw.Write(data); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return cli.CopyToContainer(ctx, containerID, "/", &buf, types.CopyToContainerOptions{AllowOverwriteDirWithFile: true})
}

// runCodexAgent attempts to execute the Codex CLI inside the Kali container in an
// autonomous mode. It expects the prompt file to exist in the container and will
// write logs and a final markdown report into the user's reports directory.
// It returns the captured report markdown (if found) and the raw combined logs.
func runCodexAgent(ctx context.Context, cli *client.Client, containerID, promptPath, target string, timeout time.Duration) (reportMD string, combinedLog string, err error) {
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	// Ensure reports dir exists
	_, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", "mkdir -p /home/pentester/reports"}, nil)

	// Construct a best-effort wrapper invocation that tries several common Codex binaries.
	// The wrapper writes two artifacts:
	//  - /home/pentester/reports/codex-log.txt
	//  - /home/pentester/reports/codex-report.md (final synthesized report)
	// Notes: CLI flags are best-effort since Codex distributions may vary; logs help triage.
	script := `set -euo pipefail
TARGET="` + target + `"
PROMPT="` + promptPath + `"
REPORT="/home/pentester/reports/codex-report.md"
LOG="/home/pentester/reports/codex-log.txt"
touch "$LOG"
echo "[codex] Target: $TARGET" | tee -a "$LOG"
echo "[codex] Prompt: $PROMPT" | tee -a "$LOG"

# Find Codex binary
if command -v codex >/dev/null 2>&1; then BIN="codex";
elif command -v codex-cli >/dev/null 2>&1; then BIN="codex-cli";
elif command -v npx >/dev/null 2>&1; then BIN="npx codex-cli";
else echo "[codex] Codex CLI not found" | tee -a "$LOG"; exit 127; fi

# Try a few common headless invocations; ignore failures and capture output.
(
  set -x
  # Preferred: system prompt file + variable target, assume flags exist
  $BIN --non-interactive --full-access --system-file "$PROMPT" --var target="$TARGET" 2>&1 || \
  $BIN --non-interactive --system-file "$PROMPT" --var target="$TARGET" 2>&1 || \
  $BIN --system-file "$PROMPT" 2>&1 <<EOF
The target domain is: $TARGET
Follow your system instructions. When finished, output a clear final markdown report.
EOF
) | tee -a "$LOG" || true

# Heuristic: extract last markdown section as report if no explicit file was written
if [ ! -s "$REPORT" ]; then
  echo "\n\n# Final Report\n" >> "$REPORT"
  tail -n 500 "$LOG" >> "$REPORT" || true
fi

echo "[codex] Completed. Report at $REPORT" | tee -a "$LOG"
`

	// Apply timeout via bash 'timeout' if available to ensure job completes.
	cmd := []string{"bash", "-lc", fmt.Sprintf("(command -v timeout >/dev/null 2>&1 && timeout %ds bash -lc %q) || bash -lc %q", int(timeout.Seconds()), script, script)}
	out, errOut, code, runErr := runExec(ctx, cli, containerID, cmd, []string{
		"CODEX_CLI_APPROVAL_POLICY=never",
		"CODEX_CLI_FULL_ACCESS=1",
		"CI=1",
		"TERM=xterm-256color",
	})
	combined := out + errOut
	// Try to fetch artifacts regardless of exit code
	rep, _ := copySingleFileFromContainer(ctx, cli, containerID, "/home/pentester/reports/codex-report.md")
	logB, _ := copySingleFileFromContainer(ctx, cli, containerID, "/home/pentester/reports/codex-log.txt")
	if len(logB) > 0 {
		combined = string(logB)
	}
	if runErr != nil || code != 0 {
		// include stdout/err to help diagnose but still return any report we captured
		if len(rep) == 0 {
			return "", combined, fmt.Errorf("codex agent run failed: %w (code=%d)", runErr, code)
		}
		return string(rep), combined, nil
	}
	return string(rep), combined, nil
}

// copySingleFileFromContainer retrieves a single file from container as []byte.
func copySingleFileFromContainer(ctx context.Context, cli *client.Client, containerID, path string) ([]byte, error) {
	rc, _, err := cli.CopyFromContainer(ctx, containerID, path)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	tr := tar.NewReader(rc)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag == tar.TypeReg {
			var buf bytes.Buffer
			if _, err := io.Copy(&buf, tr); err != nil {
				return nil, err
			}
			return buf.Bytes(), nil
		}
	}
	return nil, fmt.Errorf("file not found in tar: %s", path)
}

// createKaliContainer creates and starts a Kali container ready to run tools.
func createKaliContainer(ctx context.Context, cli *client.Client, name string) (string, error) {
    imageRef := getKaliImage()
    if err := ensureImage(ctx, cli, imageRef); err != nil {
        return "", err
    }
    cfg := &container.Config{
        Image:        imageRef,
        Tty:          true,
        Cmd:          strslice.StrSlice{"bash", "-lc", "sleep infinity"},
        AttachStdout: false,
        AttachStderr: false,
    }
	hostCfg := &container.HostConfig{
		AutoRemove: true,
		Mounts:     []mount.Mount{},
	}
	resp, err := cli.ContainerCreate(ctx, cfg, hostCfg, nil, nil, name)
	if err != nil {
		return "", err
	}
    if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
        return "", err
    }
	return resp.ID, nil
}

// installTools installs nmap and nikto in the Kali container.
func installTools(ctx context.Context, cli *client.Client, containerID string) error {
	// Fast path: if tools already exist (custom image), skip installation.
	check := "command -v nmap >/dev/null 2>&1 && command -v nikto >/dev/null 2>&1"
	_, _, code, _ := runExec(ctx, cli, containerID, []string{"bash", "-lc", check}, nil)
	if code == 0 {
		return nil
	}
	// Fallback: install minimal tools needed by the orchestrator.
	cmds := []string{
		"apt-get update -y",
		"DEBIAN_FRONTEND=noninteractive apt-get install -y nmap nikto && apt-get purge -y --auto-remove && rm -rf /var/lib/apt/lists/*",
	}
	for _, c := range cmds {
		_, _, code, err := runExec(ctx, cli, containerID, []string{"bash", "-lc", c}, nil)
		if err != nil || code != 0 {
			return fmt.Errorf("failed to run '%s': %w (code=%d)", c, err, code)
		}
	}
	return nil
}

// runNmap runs nmap and returns XML output bytes.
func runNmap(ctx context.Context, cli *client.Client, containerID, target string) ([]byte, string, error) {
	outPath := "/tmp/nmap.xml"
	cmd := fmt.Sprintf("nmap -Pn -sV -O -T4 -oX %s %s", outPath, target)
	start := time.Now()
	_, _, code, err := runExec(ctx, cli, containerID, []string{"bash", "-lc", cmd}, nil)
	duration := time.Since(start).String()
	if err != nil || code != 0 {
		return nil, duration, fmt.Errorf("nmap failed: %w (code=%d)", err, code)
	}
	data, err := copySingleFileFromContainer(ctx, cli, containerID, outPath)
	return data, duration, err
}

// runNikto runs nikto and returns text output bytes.
func runNikto(ctx context.Context, cli *client.Client, containerID, target string) ([]byte, string, error) {
	outPath := "/tmp/nikto.txt"
	url := fmt.Sprintf("http://%s", target)
	cmd := fmt.Sprintf("nikto -host %s -output %s", url, outPath)
	start := time.Now()
	_, _, code, err := runExec(ctx, cli, containerID, []string{"bash", "-lc", cmd}, nil)
	duration := time.Since(start).String()
	if err != nil || code != 0 {
		return nil, duration, fmt.Errorf("nikto failed: %w (code=%d)", err, code)
	}
	data, err := copySingleFileFromContainer(ctx, cli, containerID, outPath)
	return data, duration, err
}

// runMasscan performs a quick TCP scan to discover open ports. Returns a sorted unique list of ports.
func runMasscan(ctx context.Context, cli *client.Client, containerID, target string, rate int) ([]int, string, error) {
	// Default modest rate to avoid overwhelming networks if not specified
	if rate <= 0 {
		rate = 1000
	}
	outPath := "/tmp/masscan.txt"
	// masscan output format: list with port/proto and host. We use -oL for easy parsing.
	cmd := fmt.Sprintf("masscan %s -p1-65535 --rate %d -oL %s || true", target, rate, outPath)
	start := time.Now()
	_, _, _, _ = runExec(ctx, cli, containerID, []string{"bash", "-lc", cmd}, nil)
	duration := time.Since(start).String()
	b, err := copySingleFileFromContainer(ctx, cli, containerID, outPath)
	if err != nil || len(b) == 0 {
		return nil, duration, err
	}
	// Parse lines like: "open,tcp,80,1.2.3.4,ttl"
	ports := make(map[int]struct{})
	lines := bytes.Split(b, []byte("\n"))
	for _, ln := range lines {
		f := bytes.Split(bytes.TrimSpace(ln), []byte{','})
		if len(f) < 3 {
			continue
		}
		if string(f[0]) != "open" {
			continue
		}
		// f[2] is port number
		var p int
		if _, err := fmt.Sscanf(string(f[2]), "%d", &p); err == nil && p > 0 {
			ports[p] = struct{}{}
		}
	}
	if len(ports) == 0 {
		return nil, duration, nil
	}
	// sort
	out := make([]int, 0, len(ports))
	for p := range ports {
		out = append(out, p)
	}
	sort.Ints(out)
	return out, duration, nil
}

// runNmapWithPorts runs nmap restricted to a provided list of ports for speed.
func runNmapWithPorts(ctx context.Context, cli *client.Client, containerID, target string, ports []int) ([]byte, string, error) {
	outPath := "/tmp/nmap.xml"
	portArg := ""
	if len(ports) > 0 {
		// build like 80,443,8080
		var b bytes.Buffer
		for i, p := range ports {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "%d", p)
		}
		portArg = "-p " + b.String()
	}
	cmd := fmt.Sprintf("nmap -Pn -sV -O -T4 %s -oX %s %s", portArg, outPath, target)
	start := time.Now()
	_, _, code, err := runExec(ctx, cli, containerID, []string{"bash", "-lc", cmd}, nil)
	duration := time.Since(start).String()
	if err != nil || code != 0 {
		return nil, duration, fmt.Errorf("nmap failed: %w (code=%d)", err, code)
	}
	data, err := copySingleFileFromContainer(ctx, cli, containerID, outPath)
	return data, duration, err
}
