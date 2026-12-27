#!/bin/sh
# Puts Smooth Operator in your launcher, with its icons (Linux desktops).
#
#   sh install.sh             the desktop app, the terminal app and a launcher entry for each
#   sh install.sh --remove    take them out again
#
# Everything goes under your home folder; nothing needs root.
set -eu
REPO=mbergo/smooth-operator-demo
RAW=https://raw.githubusercontent.com/$REPO/main
DATA=${XDG_DATA_HOME:-$HOME/.local/share}
APPS=$DATA/applications
ICONS=$DATA/icons/hicolor
HOMEDIR=$DATA/smooth-operator
SIZES="48 64 128 256 512"

refresh() {
  if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database "$APPS" >/dev/null 2>&1 || true; fi
  if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -q -t -f "$ICONS" >/dev/null 2>&1 || true; fi
}

if [ "${1:-}" = "--remove" ]; then
  rm -f "$APPS/smooth-operator.desktop" "$APPS/smooth-terminal.desktop"
  rm -rf "$HOMEDIR"
  for s in $SIZES; do rm -f "$ICONS/${s}x${s}/apps/smooth-operator.png" "$ICONS/${s}x${s}/apps/smooth-terminal.png"; done
  refresh
  echo "Smooth Operator removed."
  exit 0
fi

[ "$(uname -s)" = Linux ] || { echo "This installer is for Linux desktops. On macOS, use the one-line install in the README." >&2; exit 1; }
arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
here=$(cd "$(dirname "$0")" 2>/dev/null && pwd || pwd)

get() { curl -fsSL "$1" -o "$2"; }   # get <url> <file>
icon() {                             # icon <file in icons/> <destination>: from a clone when there is one
  if [ -f "$here/icons/$1" ]; then cp "$here/icons/$1" "$2"; else get "$RAW/icons/$1" "$2"; fi
}

mkdir -p "$HOMEDIR" "$APPS"

echo "Getting the terminal app..."
get "https://github.com/$REPO/releases/latest/download/smooth-linux-$arch" "$HOMEDIR/smooth"
chmod +x "$HOMEDIR/smooth"

desktop=no
if [ "$arch" = amd64 ]; then
  echo "Getting the desktop app..."
  url=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | grep -o 'https://[^"]*x86_64\.AppImage' | head -n 1)
  [ -n "$url" ] || { echo "No desktop app in the latest release." >&2; exit 1; }
  get "$url" "$HOMEDIR/Smooth-Operator.AppImage"
  chmod +x "$HOMEDIR/Smooth-Operator.AppImage"
  desktop=yes
fi

for s in $SIZES; do
  mkdir -p "$ICONS/${s}x${s}/apps"
  icon "smooth-operator-$s.png" "$ICONS/${s}x${s}/apps/smooth-operator.png"
  icon "smooth-terminal-$s.png" "$ICONS/${s}x${s}/apps/smooth-terminal.png"
done

# The entry is named after the app's window id, so a dock shows this icon for the running window.
if [ "$desktop" = yes ]; then
  cat > "$APPS/smooth-operator.desktop" <<ENTRY
[Desktop Entry]
Type=Application
Name=Smooth Operator
Comment=Say what you want, review the plan, approve it
Exec="$HOMEDIR/Smooth-Operator.AppImage" --no-sandbox %U
Icon=smooth-operator
Terminal=false
Categories=Development;
StartupWMClass=smooth-operator
ENTRY
fi

cat > "$APPS/smooth-terminal.desktop" <<ENTRY
[Desktop Entry]
Type=Application
Name=Smooth Operator (terminal)
Comment=The Smooth Operator console in your terminal
Exec="$HOMEDIR/smooth" demo
Icon=smooth-terminal
Terminal=true
Categories=Development;
ENTRY

refresh
echo "Done. Look for Smooth Operator in your launcher."
echo "To remove it: sh install.sh --remove"
