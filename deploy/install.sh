#!/usr/bin/env sh
set -eu

APP_HOME=/opt/ikuaipasser
APP_USER=ikuaipasser
SERVICE_FILE=/etc/systemd/system/ikuaipasser.service
PACKAGE_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

if [ "$(id -u)" -ne 0 ]; then
  echo "请使用 root 运行：sudo sh install.sh" >&2
  exit 1
fi

if ! id "$APP_USER" >/dev/null 2>&1; then
  if command -v useradd >/dev/null 2>&1; then
    useradd --system --home-dir "$APP_HOME" --shell /usr/sbin/nologin "$APP_USER"
  else
    adduser -S -h "$APP_HOME" -s /sbin/nologin "$APP_USER"
  fi
fi

install -d -m 0755 "$APP_HOME" "$APP_HOME/frontend" "$APP_HOME/frontend/dist"
install -m 0755 "$PACKAGE_DIR/ikuaipasser" "$APP_HOME/ikuaipasser"
cp -R "$PACKAGE_DIR/frontend/dist/." "$APP_HOME/frontend/dist/"
chown -R "$APP_USER:$APP_USER" "$APP_HOME"

if command -v systemctl >/dev/null 2>&1; then
  install -m 0644 "$PACKAGE_DIR/ikuaipasser.service" "$SERVICE_FILE"
  systemctl daemon-reload
  systemctl enable --now ikuaipasser.service
  echo "安装完成：http://服务器IP:18080"
  echo "查看日志：journalctl -u ikuaipasser -f"
else
  echo "安装完成。当前系统没有 systemd，请手动运行："
  echo "cd $APP_HOME && ./ikuaipasser"
fi
