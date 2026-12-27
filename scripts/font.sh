#!/bin/sh
# usage: scripts/font.sh PICON_PLUS_TTF
#
# puts picon+, the icon font WLDE builds (result/data/picon+.ttf), where every
# nein.ar site of MICE takes it from: static/fonts, served with a long cache.
# the name carries the sum of the font, so a new font is a new address and the
# old one can be cached for ever. the old ones stay, for pages not rebuilt yet.
# its licence is in the names of the font
set -eu

[ $# -eq 1 ] || { echo "usage: $0 picon+.ttf" >&2; exit 2; }
ttf=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "${tmp:?}"' EXIT

cp "$ttf" "$tmp/font.ttf"
woff2_compress "$tmp/font.ttf" > /dev/null 2>&1 || { echo "font.sh: woff2_compress failed on $ttf" >&2; exit 1; }
sum=$(sha256sum "$tmp/font.woff2" | cut -c1-8)

mkdir -p static/fonts
cp "$tmp/font.woff2" "static/fonts/picon-plus.$sum.woff2"
# the engine names the address, for every site built with it
css=portsMaster/core/theme/base/static/assets/icons.css
sed "s,/fonts/picon-plus\.[0-9a-f]*\.woff2,/fonts/picon-plus.$sum.woff2," "$css" > "$tmp/icons.css"
cp "$tmp/icons.css" "$css"
echo "static/fonts/picon-plus.$sum.woff2"
