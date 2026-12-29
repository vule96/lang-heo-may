#!/bin/bash
# Nghe thử bản Windows khi không có loa: chạy trong Wine, thu đúng tiếng phát ra loa rồi so với nhạc mở đầu mà bộ trộn làm ra.
# Bản 1.0.1 rè to hết cỡ trên mọi máy vì chưa ai làm bước này. Phải chạy trước mỗi lần giao.
# Cần: go, wine64, xvfb, pulseaudio, pulseaudio-utils, python3-numpy.   nghe.sh game.exe
exe=$(realpath "$1") here=$(cd "$(dirname "$0")" && pwd) tmp=$(mktemp -d); home=${WINE_HOME:-/tmp/heomay-nghe}
mkdir -p "$home" "$tmp/loa"
export PULSE_SERVER="unix:$tmp/loa/tieng"
HOME="$tmp/loa" pulseaudio -n --daemonize=no --exit-idle-time=-1 --use-pid-file=no --log-target=null \
	--load="module-native-protocol-unix auth-anonymous=1 socket=$tmp/loa/tieng" --load="module-null-sink sink_name=loa rate=48000" & pulse=$!
sleep 1
run() { env -i HOME="$home" PATH="$PATH" USER="${USER:-root}" LANG=C.UTF-8 WINEDEBUG=-all WINEPREFIX="$home/prefix" PULSE_SERVER="$PULSE_SERVER" \
	EBITENGINE_GRAPHICS_LIBRARY=opengl LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a -s "-screen 0 1280x720x24" "$@"; }
wine=$(command -v wine64 || command -v wine || echo /usr/lib/wine/wine64)
[ -d "$home/prefix/drive_c" ] || { run "$wine" wineboot -i; run "$wine" reg add 'HKCU\Software\Wine\Drivers' /v Audio /d pulse /f; } >/dev/null 2>&1
parec --device=loa.monitor --rate=48000 --channels=2 --format=float32le > "$tmp/thu.f32" 2>/dev/null & thu=$!
run bash -c '"$0" "$1" >/dev/null 2>&1 & p=$!; sleep 16; kill $p; sleep 1; wineserver -k' "$wine" "$exe"
kill $thu $pulse 2>/dev/null; wait 2>/dev/null
(cd "$here/.." && go run ./cmd/xuong nhac "$tmp/goc.wav" mo_dau 24 >/dev/null) && python3 - "$tmp/thu.f32" "$tmp/goc.wav" <<'P'
import sys, numpy as np
got = np.fromfile(sys.argv[1], '<f4'); got = got[: len(got) // 2 * 2].reshape(-1, 2).mean(1)
loud = np.nonzero(np.abs(got) > 1e-3)[0]
if not len(loud): sys.exit('HỎNG: không có tiếng nào ra loa')
got = got[loud[0]:loud[-1]]
ref = np.frombuffer(open(sys.argv[2], 'rb').read()[44:], '<i2').reshape(-1, 2).mean(1) / 32768
def spec(x, n=2048): return np.log(np.array([np.abs(np.fft.rfft(x[i:i + n] * np.hanning(n)))[2:200] for i in range(0, len(x) - n, 480)]) + 1e-4)
R, S = spec(ref), spec(got)[:900]
like = max(np.corrcoef(S[: len(R) - o].ravel(), R[o:o + len(S)].ravel())[0, 1] for o in range(0, 600, 2))
db = 20 * np.log10(np.sqrt((got ** 2).mean()) / np.sqrt((ref[48000 * 3:] ** 2).mean()))
ok = like > .8 and -12 < db < 8  # máy không có card đồ họa hay hụt tiếng lúc mới mở nên nhỏ hơn vài dB, không phải lỗi
print(f"{'ĐÚNG' if ok else 'HỎNG'}: giống bản nhạc gốc {like:.2f} (cần trên 0.80), to hơn gốc {db:+.1f} dB (cần từ -12 tới 8)")
sys.exit(not ok)
P
r=$?; rm -rf "$tmp"; exit $r
