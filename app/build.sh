#!/bin/sh
# Đóng gói cho Windows: một tệp exe chứa trọn trò chơi, bộ cài cho tệp đó, rồi bộ cài nằm trong zip để gửi.
#   sh app/build.sh [thư-mục-ghi]     mặc định ghi vào dist/
# Cần Go và NSIS (Linux: apt install nsis zip, Mac: brew install makensis). Lần đầu cần mạng để tải thư viện.
# Số phiên bản lấy từ Version trong internal/scene/title.go.
set -e
cd "$(dirname "$0")"
mkdir -p "${1:-../dist}"
to=$(cd "${1:-../dist}" && pwd); exe="$to/Lang Heo May.exe"; setup="$to/Lang-Heo-May-Windows-Setup.exe"
version=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' ../internal/scene/title.go)
IFS=. read -r a b c <<V
$version
V
c=${c:-0}
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0 -64 -o ../cmd/heomay/heomay_windows_amd64.syso \
	-ver-major "$a" -ver-minor "$b" -ver-patch "$c" -product-ver-major "$a" -product-ver-minor "$b" -product-ver-patch "$c" \
	-file-version "$a.$b.$c.0" -product-version "$version" versioninfo.json
(cd .. && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o "$exe" ./cmd/heomay)
makensis -V2 -INPUTCHARSET UTF8 "-DVERSION=$version" "-DVERSION4=$a.$b.$c.0" "-DSOURCE=$exe" -DLICENSES=../THIRD-PARTY-LICENSES.txt "-DOUT=$setup" setup.nsi
rm -f "$to/Lang-Heo-May-Windows.zip"
(cd "$to" && zip -q -9 Lang-Heo-May-Windows.zip Lang-Heo-May-Windows-Setup.exe)
ls -l "$to"
