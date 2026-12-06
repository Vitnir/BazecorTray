#!/usr/bin/env bash
# Regenerates all images derived from icon.png.
# Requires ImageMagick 7 (magick) and Python 3 with Pillow.
set -euo pipefail
cd "$(dirname "$0")/.."

background="#0E0D0C" # background colour of icon.png
yellow="FEF911"      # brand yellow of the logo

mkdir -p packaging/assets packaging/macos/resources

# Icon theme sizes for Linux.
for size in 48 128 256 512; do
  magick icon.png -resize "${size}x${size}" "packaging/assets/icon-${size}.png"
done

# Logo without background: the luminance of icon.png becomes the alpha channel
# of a solid brand-yellow image, which keeps anti-aliased edges clean.
python3 - "$yellow" <<'PY'
import sys
from PIL import Image

colour = tuple(int(sys.argv[1][i:i + 2], 16) for i in (0, 2, 4))
luminance = Image.open("icon.png").convert("L")
low, high = int(0.08 * 255), int(0.85 * 255)
alpha = luminance.point(
    lambda v: 0 if v <= low else 255 if v >= high else (v - low) * 255 // (high - low)
)
logo = Image.new("RGBA", luminance.size, colour + (255,))
logo.putalpha(alpha)
logo = logo.crop(logo.getbbox())
logo.thumbnail((900, 900), Image.LANCZOS)
canvas = Image.new("RGBA", (1024, 1024), (0, 0, 0, 0))
canvas.paste(logo, ((1024 - logo.width) // 2, (1024 - logo.height) // 2), logo)
canvas.save("packaging/assets/logo-transparent.png", optimize=True)
PY

# Windows setup wizard images in 100 % and 200 % scaling.
for factor in 1 2; do
  magick -size "$((164 * factor))x$((314 * factor))" "xc:${background}" \
    \( packaging/assets/logo-transparent.png -resize "$((120 * factor))x$((120 * factor))" \) \
    -gravity center -composite -type truecolor "BMP3:packaging/windows/wizard-large-${factor}00.bmp"
  magick icon.png -resize "$((55 * factor))x$((55 * factor))" -type truecolor \
    "BMP3:packaging/windows/wizard-small-${factor}00.bmp"
done

# macOS installer background.
magick packaging/assets/logo-transparent.png -resize 220x220 PNG32:packaging/macos/resources/background.png
