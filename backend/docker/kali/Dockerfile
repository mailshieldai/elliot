# syntax=docker/dockerfile:1.7
FROM kalilinux/kali-rolling:latest AS base

# Update and install essential penetration testing tools
RUN set -eux; \
    apt-get update; \
    DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        # Basic utilities
        ca-certificates curl wget git vim nano net-tools iputils-ping dnsutils \
        # Python and dependencies
        python3 python3-pip python3-venv \
        # Build tools
        build-essential \
        # Network scanning
        nmap masscan \
        # Web scanning
        nikto dirb gobuster \
        # Subdomain enumeration
        amass sublist3r \
        # Web app scanners
        wpscan sqlmap \
        # Additional tools
        seclists \
        # Process management
        procps; \
    # Clean up
    apt-get clean; \
    rm -rf /var/lib/apt/lists/*

# Install Node.js 20 from NodeSource (multi-stage to keep size down)
FROM node:20-bookworm-slim AS node-stage

FROM base AS final

# Copy Node.js from the node stage
COPY --from=node-stage /usr/local/bin/node /usr/local/bin/
COPY --from=node-stage /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && \
    ln -s /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

# Install Codex CLI globally (replace with actual package name if different)
ARG CODEX_CLI_PKG=codex-cli
RUN npm install -g ${CODEX_CLI_PKG} || echo "Codex CLI package not found, will try npx at runtime"

# Set environment variables for Codex CLI autonomous operation
ENV CODEX_CLI_APPROVAL_POLICY=never \
    CODEX_CLI_FULL_ACCESS=1 \
    CODEX_AUTO_MODE=true \
    CODEX_NO_INTERACTIVE=true

# Copy the wrapper script
COPY run-codex-pt.sh /usr/local/bin/run-codex-pt
RUN chmod +x /usr/local/bin/run-codex-pt

# Create non-root user 'pentester' with passwordless sudo
ARG PENTESTER_UID=1000
ARG PENTESTER_GID=1000
RUN set -eux; \
    groupadd -g ${PENTESTER_GID} pentester || true; \
    useradd -m -s /bin/bash -u ${PENTESTER_UID} -g ${PENTESTER_GID} pentester || true; \
    mkdir -p /etc/sudoers.d; \
    echo "pentester ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/010_pentester-nopasswd; \
    chmod 0440 /etc/sudoers.d/010_pentester-nopasswd

# Prepare working directories for scans, reports, and wordlists
RUN set -eux; \
    install -d -o pentester -g pentester /home/pentester/scans /home/pentester/reports /home/pentester/wordlists; \
    # Symlink seclists for convenience
    if [ -d /usr/share/seclists ]; then ln -s /usr/share/seclists /home/pentester/wordlists/seclists || true; fi

# Grant capabilities to network tools so they work as non-root
RUN set -eux; \
    setcap cap_net_raw,cap_net_admin+eip /usr/bin/nmap || true; \
    setcap cap_net_raw,cap_net_admin+eip /usr/bin/masscan || true

USER pentester
WORKDIR /home/pentester/scans

# Default to interactive shell. Compose overrides command as needed.
CMD ["bash"]