#!/bin/bash
# Chơi thử bản Windows trên Linux bằng Wine, bấm phím và chuột thật theo kịch bản (lệnh: xem bam.py).
# Cần: wine64, xvfb, imagemagick, python3-xlib.
# wine.sh game.exe kich_ban.txt anh/o_ [1280x720]
export HOME=${WINE_HOME:-/tmp/heomay-wine} WINEDEBUG=-all EBITENGINE_GRAPHICS_LIBRARY=opengl LIBGL_ALWAYS_SOFTWARE=1
export WINEPREFIX=$HOME/prefix here="$(cd "$(dirname "$0")" && pwd)" exe="$1" script="$2" out="$3"
mkdir -p "$HOME" "$(dirname "$out")"
[ -f "$HOME/.asoundrc" ] || printf 'pcm.!default { type null }\nctl.!default { type null }\n' > "$HOME/.asoundrc" # máy không có loa
xvfb-run -a -s "-screen 0 ${4:-1920x1080}x24" bash -c '
"$(command -v wine64 || echo /usr/lib/wine/wine64)" "$exe" & P=$!
sleep 9
python3 "$here/bam.py" "$out" < "$script"
kill $P; sleep 1'
