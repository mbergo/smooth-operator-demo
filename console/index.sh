#!/bin/sh
# Builds the page the console serves: ttyd's own page with our tab icon and title.
# Usage: index.sh <icon.png> <output.html>     (runs while the image is built)
set -eu
icon=$(base64 "$1" | tr -d '\n')

ttyd -p 7999 true >/dev/null 2>&1 &
pid=$!
tries=0
until wget -qO /tmp/ttyd.html http://127.0.0.1:7999/ 2>/dev/null; do
  tries=$((tries + 1))
  [ "$tries" -lt 40 ] || { echo "index.sh: ttyd did not answer" >&2; exit 1; }
  sleep 0.25
done
kill "$pid"

sed -e "s|<link rel=\"icon\"[^>]*>|<link rel=\"icon\" type=\"image/png\" href=\"data:image/png;base64,$icon\">|" \
    -e 's|<title>[^<]*</title>|<title>Smooth Operator</title>|' /tmp/ttyd.html > "$2"
rm -f /tmp/ttyd.html

# Stop the build if ttyd's page changed shape and nothing was swapped.
grep -q "base64,$(printf %s "$icon" | cut -c1-48)" "$2" || { echo "index.sh: tab icon was not replaced" >&2; exit 1; }
grep -q '<title>Smooth Operator</title>' "$2" || { echo "index.sh: title was not replaced" >&2; exit 1; }
