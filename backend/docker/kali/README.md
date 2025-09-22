# Kali Penetration Testing Container

This image provides a secure, non-root Kali environment with popular recon and web testing tools for local development and CI pipelines.

- Base: `kalilinux/kali-rolling:latest`
- Tools: nmap, nikto, dnsutils, amass, sublist3r, wpscan, sqlmap, dirb, gobuster, masscan, seclists
- Node.js: v20 (from official Node image)
- Codex CLI: installed globally via npm (package name configurable with `CODEX_CLI_PKG`)
- User: non-root `pentester` with passwordless sudo
- Capabilities: `NET_RAW`, `NET_ADMIN` added to container; binaries `nmap` and `masscan` granted `cap_net_raw,cap_net_admin` so they work as non-root

## Build

```bash
cd backend
# Build image and tag as mailshieldai/kali-pt:latest
docker compose build kali
```

If the Codex CLI npm package differs from `codex-cli`, pass build-arg:

```bash
docker compose build --build-arg CODEX_CLI_PKG=@your-org/codex-cli kali
```

## Run (interactive)

```bash
# Start an interactive shell with mounted volumes
cd backend
docker compose run --rm kali
# Inside container (running as user 'pentester')
node -v
nmap --version
nikto -Help | head -n 3
```

Artifacts stay in `backend/scans` and `backend/reports` on the host.

## Example Commands

```bash
# Basic port/service scan
nmap -Pn -sV -O -T4 -oX /home/pentester/reports/nmap.xml example.com

# Web server baseline
nikto -host http://example.com -output /home/pentester/reports/nikto.txt

# Directory brute-force
gobuster dir -u http://example.com -w /home/pentester/wordlists/seclists/Discovery/Web-Content/raft-medium-directories.txt -o /home/pentester/reports/gobuster.txt

# Subdomain enumeration
amass enum -d example.com -o /home/pentester/reports/amass.txt

# WordPress site check
wpscan --url https://example.com --no-update --format cli-no-color -o /home/pentester/reports/wpscan.txt

# SQLi probe
sqlmap -u "http://example.com/page?id=1" --batch --output-dir=/home/pentester/reports

# High-speed port scan (requires raw sockets; already permitted)
masscan 0.0.0.0/0 -p80,443 --rate 1000 -oL /home/pentester/reports/masscan.txt || true
```

## Security Notes

- Non-root default user with `sudo` but compose sets `security_opt: no-new-privileges:true`.
- No exposed ports. Use `network_mode: host` only if you understand the risks and only on Linux.
- Minimal packages with `--no-install-recommends`; apt caches cleaned.
- `setcap` applied to enable raw networking from non-root for required tools only.

## Integration with Backend

- The Go backend can use this image by setting `KALI_IMAGE` env var to `mailshieldai/kali-pt:latest` (already defaulted in code).
- Orchestration runs tools in short-lived containers; this image already includes the toolchain, so no per-run `apt-get` is needed.

## Troubleshooting

- If Codex CLI fails to install during build, set the correct npm package via `--build-arg CODEX_CLI_PKG=...` or remove that step if not needed.
- On macOS/Windows, raw socket scans may be limited by Docker Desktop’s VM networking; prefer Linux for masscan.

