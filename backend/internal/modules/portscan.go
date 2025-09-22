package modules

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

type PortScanMode string

const (
	PortsTop    PortScanMode = "top"  // fast common ports
	PortsFull   PortScanMode = "full" // all TCP 1-65535
	PortsCustom PortScanMode = "custom"
)

type PortScanOptions struct {
	Mode      PortScanMode
	Custom    string // e.g., "22,80,443,8000-8100"
	WithUDP   bool
	DetectSvc bool // -sV
	DetectOS  bool // -O
	MinRate   int  // --min-rate
}

type PortService struct {
	Port    int
	Proto   string
	State   string
	Service string
	Product string
	Version string
}

type HostFingerprint struct {
	Addresses []string
	OS        string
}

type PortScanResult struct {
	Target      string
	Services    []PortService
	Fingerprint HostFingerprint
}

// RunPortScan executes nmap inside the Kali container and parses XML results.
func RunPortScan(ctx context.Context, cli *client.Client, containerID, target string, opt PortScanOptions) (*PortScanResult, error) {
	args := []string{"nmap", "-Pn", "-oX", "/tmp/ps.xml"}
	if opt.DetectSvc {
		args = append(args, "-sV")
	}
	if opt.DetectOS {
		args = append(args, "-O")
	}
	switch opt.Mode {
	case PortsTop:
		args = append(args, "-F")
	case PortsFull:
		args = append(args, "-p-")
	case PortsCustom:
		if strings.TrimSpace(opt.Custom) != "" {
			args = append(args, "-p", opt.Custom)
		}
	default:
		args = append(args, "-F")
	}
	if opt.WithUDP {
		args = append(args, "-sU")
	}
	if opt.MinRate > 0 {
		args = append(args, "--min-rate", fmt.Sprint(opt.MinRate))
	}
	args = append(args, target)

	_, _, code, err := runExec(ctx, cli, containerID, []string{"bash", "-lc", strings.Join(args, " ")}, nil)
	if err != nil || code != 0 {
		return nil, err
	}

	data, err := copySingleFileFromContainer(ctx, cli, containerID, "/tmp/ps.xml")
	if err != nil {
		return nil, err
	}
	return parseNmapXML(target, data)
}

// Minimal Nmap XML structs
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
	State string `xml:"state,attr"`
}
type nmapOS struct {
	OSMatches []nmapOSMatch `xml:"osmatch"`
}
type nmapOSMatch struct {
	Name string `xml:"name,attr"`
}

func parseNmapXML(target string, xmlBytes []byte) (*PortScanResult, error) {
	var run nmapRun
	if err := xml.Unmarshal(xmlBytes, &run); err != nil {
		return nil, err
	}
	res := &PortScanResult{Target: target}
	svc := make([]PortService, 0, 32)
	addrs := make([]string, 0, 2)
	for _, h := range run.Hosts {
		for _, a := range h.Addresses {
			addrs = append(addrs, a.Addr)
		}
		for _, ps := range h.Ports {
			for _, p := range ps.Ports {
				state := ""
				if p.State != nil {
					state = p.State.State
				}
				ns := PortService{Port: p.PortID, Proto: p.Protocol, State: state}
				if p.Service != nil {
					ns.Service = p.Service.Name
					ns.Product = p.Service.Product
					ns.Version = p.Service.Version
				}
				svc = append(svc, ns)
			}
		}
		if h.OS != nil && len(h.OS.OSMatches) > 0 {
			res.Fingerprint.OS = h.OS.OSMatches[0].Name
		}
	}
	sort.SliceStable(svc, func(i, j int) bool { return svc[i].Port < svc[j].Port })
	res.Services = svc
	res.Fingerprint.Addresses = addrs
	return res, nil
}

// local copies of helpers to avoid dependency on unexported internals
func runExec(ctx context.Context, cli *client.Client, containerID string, cmd []string, env []string) (stdout string, stderr string, exitCode int, err error) {
	exec, err := cli.ContainerExecCreate(ctx, containerID, types.ExecConfig{AttachStderr: true, AttachStdout: true, Env: env, Cmd: cmd})
	if err != nil {
		return "", "", -1, err
	}
	att, err := cli.ContainerExecAttach(ctx, exec.ID, types.ExecStartCheck{})
	if err != nil {
		return "", "", -1, err
	}
	defer att.Close()
	var outBuf bytes.Buffer
	if _, err := io.Copy(&outBuf, att.Reader); err != nil {
		return "", "", -1, err
	}
	inspect, err := cli.ContainerExecInspect(ctx, exec.ID)
	if err != nil {
		return outBuf.String(), "", -1, err
	}
	return outBuf.String(), "", inspect.ExitCode, nil
}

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
		if hdr.FileInfo().IsDir() {
			continue
		}
		var buf bytes.Buffer
		if _, err := io.Copy(&buf, tr); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	return nil, nil
}
