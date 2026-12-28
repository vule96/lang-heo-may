#!/bin/bash
# Chơi thử bản Windows trên Linux bằng Wine, bấm phím và chuột thật theo kịch bản (lệnh: xem bam.py).
# Cần: wine64, xvfb, imagemagick, python3-xlib. Lần đầu mất chừng một phút vì Wine phải dựng ổ C.
# wine.sh game.exe kich_ban.txt anh/o_ [1280x720]
exe=$(realpath "$1") script=$(realpath "$2") size=${4:-1920x1080}
mkdir -p "$(dirname "$3")"; out=$(realpath "$(dirname "$3")")/$(basename "$3")
home=${WINE_HOME:-/tmp/heomay-wine}; mkdir -p "$home"
[ -f "$home/.asoundrc" ] || printf 'pcm.!default { type null }\nctl.!default { type null }\n' > "$home/.asoundrc" # máy không có loa
# env -i: vài biến môi trường của máy chủ (như MALLOC_*) làm Wine sập
run() { env -i HOME="$home" PATH="$PATH" USER="${USER:-root}" LANG=C.UTF-8 WINEDEBUG=-all WINEPREFIX="$home/prefix" \
	EBITENGINE_GRAPHICS_LIBRARY=opengl LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a -s "-screen 0 ${size}x24" "$@"; }
wine=$(command -v wine64 || echo /usr/lib/wine/wine64)
[ -d "$home/prefix/drive_c" ] || run "$wine" wineboot -i
run bash -c '"$0" "$1" & p=$!; sleep 9; python3 "$2/bam.py" "$3" < "$4"; kill $p; sleep 1' "$wine" "$exe" "$(cd "$(dirname "$0")" && pwd)" "$out" "$script"
