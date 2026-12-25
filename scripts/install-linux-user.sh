#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
SYSTEMD_DIR="$HOME/.config/systemd/user"

mkdir -p "$BIN_DIR" "$SYSTEMD_DIR"
cd "$ROOT_DIR"
go build -o "$BIN_DIR/download-sorter" ./cmd/download-sorter

cat > "$SYSTEMD_DIR/download-sorter.service" <<'UNIT'
[Unit]
Description=Sort files in Downloads

[Service]
Type=oneshot
ExecStart=%h/.local/bin/download-sorter
UNIT

cat > "$SYSTEMD_DIR/download-sorter.timer" <<'UNIT'
[Unit]
Description=Run Download Sorter hourly

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
UNIT

systemctl --user daemon-reload
systemctl --user enable --now download-sorter.timer
echo "Installed. Check with: systemctl --user list-timers"
