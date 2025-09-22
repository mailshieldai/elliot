#!/usr/bin/env bash
set -euo pipefail
PROMPT="${1:-/home/pentester/scans/agent-system-prompt.md}"
TARGET="${2:-}"
TIMEOUT="${3:-15m}"
REPORT="/home/pentester/reports/codex-report.md"
LOG="/home/pentester/reports/codex-log.txt"
mkdir -p /home/pentester/reports
touch "$LOG"
echo "[run-codex-pt] prompt=$PROMPT target=$TARGET" | tee -a "$LOG"
if command -v codex >/dev/null 2>&1; then 
    BIN="codex"
elif command -v codex-cli >/dev/null 2>&1; then 
    BIN="codex-cli"
else 
    BIN="npx codex-cli"
fi
(
  set -x
  if command -v timeout >/dev/null 2>&1; then
    timeout "$TIMEOUT" bash -lc "$BIN --non-interactive --full-access --system-file '$PROMPT' --var target='$TARGET'" 2>&1
  else
    bash -lc "$BIN --non-interactive --full-access --system-file '$PROMPT' --var target='$TARGET'" 2>&1
  fi
) | tee -a "$LOG" || true
if [ ! -s "$REPORT" ]; then 
    echo -e "\n\n# Final Report\n" >> "$REPORT"
    tail -n 500 "$LOG" >> "$REPORT" || true
fi
echo "[run-codex-pt] done" | tee -a "$LOG"