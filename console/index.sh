#!/bin/sh
# Builds the page the console serves: ttyd's own page with our tab icons and title.
# Usage: index.sh <output.html> <icon-16.png> <icon-32.png> ...   (runs while the image is built)
# Each icon file name must end in -<size>.png.
set -eu
out=$1; shift

links=""
for png in "$@"; do
  size=$(basename "$png" .png | sed 's/.*-//')
  links="$links<link rel=\"icon\" type=\"image/png\" sizes=\"${size}x${size}\" href=\"data:image/png;base64,$(base64 "$png" | tr -d '\n')\">"
done

ttyd -p 7999 true >/dev/null 2>&1 &
pid=$!
tries=0
until wget -qO /tmp/ttyd.html http://127.0.0.1:7999/ 2>/dev/null; do
  tries=$((tries + 1))
  [ "$tries" -lt 40 ] || { echo "index.sh: ttyd did not answer" >&2; exit 1; }
  sleep 0.25
done
kill "$pid"

sed -e "s|<link rel=\"icon\"[^>]*>|$links|" \
    -e 's|<title>[^<]*</title>|<title>Smooth Operator</title>|' /tmp/ttyd.html > "$out"
rm -f /tmp/ttyd.html

# Stop the build if ttyd's page changed shape and nothing was swapped.
[ "$(grep -o '<link rel="icon" type="image/png" sizes=' "$out" | wc -l)" -eq "$#" ] || { echo "index.sh: tab icons were not replaced" >&2; exit 1; }
grep -q '<title>Smooth Operator</title>' "$out" || { echo "index.sh: title was not replaced" >&2; exit 1; }
