#!/bin/sh
# Install Sliver GUI's Linux desktop entry and taskbar icon for the current user.
# This is required for GNOME/Wayland panels to associate the window with an icon.
set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"

if [ -x "$SCRIPT_DIR/sliver-gui" ]; then
  APP_BIN="$SCRIPT_DIR/sliver-gui"
elif [ -x "$SCRIPT_DIR/../../build/bin/sliver-gui" ]; then
  APP_BIN="$SCRIPT_DIR/../../build/bin/sliver-gui"
else
  echo "sliver-gui binary not found next to this script or in build/bin" >&2
  exit 1
fi

if [ -f "$SCRIPT_DIR/sliver-gui.png" ]; then
  ICON_SRC="$SCRIPT_DIR/sliver-gui.png"
elif [ -f "$SCRIPT_DIR/../../frontend/icons/ICON.png" ]; then
  ICON_SRC="$SCRIPT_DIR/../../frontend/icons/ICON.png"
else
  echo "sliver-gui.png icon not found" >&2
  exit 1
fi

ICON_DIR="$HOME/.local/share/icons/hicolor/256x256/apps"
APPS_DIR="$HOME/.local/share/applications"
DESKTOP_FILE="$APPS_DIR/sliver-gui.desktop"
mkdir -p "$ICON_DIR" "$APPS_DIR"
cp "$ICON_SRC" "$ICON_DIR/sliver-gui.png"

cat > "$DESKTOP_FILE" <<EOF
[Desktop Entry]
Type=Application
Name=Sliver GUI
Comment=Sliver C2 operator console
Exec="$APP_BIN"
Icon=sliver-gui
Terminal=false
StartupWMClass=Sliver-gui
Categories=Utility;Security;
EOF

chmod 0644 "$DESKTOP_FILE"
update-desktop-database "$APPS_DIR" 2>/dev/null || true
gtk-update-icon-cache -f -t "$HOME/.local/share/icons/hicolor" 2>/dev/null || true

echo "Installed $DESKTOP_FILE"
echo "Installed $ICON_DIR/sliver-gui.png"
echo "Launch from the application menu, or run: $APP_BIN"
echo "If the panel still shows the old icon, log out/in or restart the panel."
