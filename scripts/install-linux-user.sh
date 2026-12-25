#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
SYSTEMD_DIR="$HOME/.config/systemd/user"

mkdir -p "$BIN_DIR" "$SYSTEMD_DIR"
cd "$ROOT_DIR"
go build -o "$BIN_DIR/download-sorter" ./cmd/download-sorter

if [[ -f "$SYSTEMD_DIR/download-sorter.timer" ]]; then
  systemctl --user daemon-reload
  systemctl --user disable --now download-sorter.timer
  rm -- "$SYSTEMD_DIR/download-sorter.timer"
fi

if systemctl --user is-active --quiet download-sorter.service; then
  systemctl --user stop download-sorter.service
fi

cat > "$SYSTEMD_DIR/download-sorter.service" <<'UNIT'
[Unit]
Description=Download Sorter with HTTP status

[Service]
Type=simple
ExecStart=%h/.local/bin/download-sorter -daemon -interval 5m -http-addr 127.0.0.1:8080
Restart=on-failure
RestartSec=5
TimeoutStopSec=10

[Install]
WantedBy=default.target
UNIT

systemctl --user daemon-reload
systemctl --user enable --now download-sorter.service
echo "Installed. Check with: systemctl --user status download-sorter.service"
echo "Dashboard: http://127.0.0.1:8080/"
echo "Status API: http://127.0.0.1:8080/status"
