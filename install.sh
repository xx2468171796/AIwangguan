#!/usr/bin/env sh
set -eu

REPO="xx2468171796/AIwangguan"
INSTALL_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
BIN="$INSTALL_DIR/ai-gateway-switcher"

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "不支持的 CPU 架构: $(uname -m)" >&2; exit 1 ;;
esac

mkdir -p "$INSTALL_DIR"
URL="https://github.com/$REPO/releases/latest/download/ai-gateway-switcher-linux-$ARCH"
TMP="$(mktemp "${TMPDIR:-/tmp}/ai-gateway-switcher.XXXXXX")"
trap 'rm -f "$TMP"' EXIT HUP INT TERM

echo "正在安装 AI 网关切换器 ($ARCH)..."
if command -v curl >/dev/null 2>&1; then
  curl -fL --retry 3 "$URL" -o "$TMP"
elif command -v wget >/dev/null 2>&1; then
  wget -qO "$TMP" "$URL"
else
  echo "需要 curl 或 wget。" >&2
  exit 1
fi

chmod 755 "$TMP"
mv "$TMP" "$BIN"
trap - EXIT HUP INT TERM
echo "安装完成: $BIN"
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "请将 $INSTALL_DIR 加入 PATH。" ;;
esac
echo "运行: ai-gateway-switcher"
