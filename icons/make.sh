#!/bin/sh
# Cuts the glass tile out of each source image (transparent background) and
# writes the icon sizes next to this script. Needs ImageMagick 7 (`magick`).
#
#   smooth-operator-*.png   the product icon: helm wheel and rocket
#   smooth-terminal-*.png   the console icon: terminal window
#   favicon.ico             the product icon at 16, 32, 48 and 64 px
set -eu
cd "$(dirname "$0")"

# Both sources share one frame: the tile spans 276..1771 x 269..1780 with corner
# radius 350. The cut sits 3 px inside it so no dark background is left on the rim.
TILE="roundrectangle 279,272 1768,1777 347,347"

cut() { # cut <source image> <output name> <smallest size worth keeping>
  # "-compose Over" after the cut matters: -extent also obeys -compose.
  magick "$1" -alpha set \
    \( -size 2048x2048 xc:none -fill white -draw "$TILE" \) \
    -compose DstIn -composite -compose Over \
    -crop 1490x1506+279+272 +repage "$2-tile.png"
  # Large sizes keep a 3% margin around the tile.
  magick "$2-tile.png" -background none -gravity center -extent 1600x1600 \
    -filter Lanczos -resize 1024x1024 -strip "$2-1024.png"
  for size in 512 256 128 64; do
    [ "$size" -ge "$3" ] || continue
    magick "$2-1024.png" -filter Lanczos -resize "${size}x${size}" \
      -unsharp 0x0.4+0.3+0.01 -strip "$2-$size.png"
  done
  # Small sizes fill the whole square, so the drawing gets every pixel.
  for size in 48 32 16; do
    [ "$size" -ge "$3" ] || continue
    # At 16 px the drawing needs more contrast and colour to stay readable.
    tune=""; sharpen=0.6
    if [ "$size" -eq 16 ]; then tune="-channel RGB -sigmoidal-contrast 6,38% -modulate 112,150 +channel"; sharpen=0.9; fi
    magick "$2-tile.png" -background none -gravity center -extent 1506x1506 $tune \
      -filter Lanczos -resize "${size}x${size}" -unsharp "0x0.5+${sharpen}+0.01" -strip "$2-$size.png"
  done
  rm -f "$2-tile.png"
}

cut "Gemini_Generated_Image_989be585230d5126 (1).jpeg" smooth-operator 16
cut "Gemini_Generated_Image_989be585230d5126.jpeg"     smooth-terminal 32
magick smooth-operator-16.png smooth-operator-32.png smooth-operator-48.png smooth-operator-64.png favicon.ico
# The desktop app is packaged from ./desktop alone, so it carries its own copies.
if [ -d ../desktop ]; then
  cp smooth-operator-512.png ../desktop/build/icon.png
  cp smooth-operator-64.png ../desktop/renderer/icon.png
fi
ls -1 smooth-*.png favicon.ico
