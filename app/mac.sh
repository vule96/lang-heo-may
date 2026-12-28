#!/bin/sh
# Đóng gói cho Mac: Làng Heo May.app chạy cả chip Apple lẫn Intel, nằm trong một tệp .dmg để kéo vào Applications.
#   sh app/mac.sh [thư-mục-ghi]       mặc định ghi vào dist/
# Phải chạy trên máy Mac (phần mở cửa sổ cần bộ biên dịch của Apple): cài Go và chạy xcode-select --install một lần.
# Số phiên bản lấy từ Version trong internal/scene/title.go.
set -e
cd "$(dirname "$0")"
[ "$(uname)" = Darwin ] || { echo "app/mac.sh chỉ chạy được trên máy Mac." >&2; exit 1; }
mkdir -p "${1:-../dist}"
to=$(cd "${1:-../dist}" && pwd); dmg="$to/Lang-Heo-May-Mac.dmg"
version=$(sed -n 's/^const Version = "\(.*\)"$/\1/p' ../internal/scene/title.go)
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
app="$tmp/dmg/Lang Heo May.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"

export MACOSX_DEPLOYMENT_TARGET=13.0 # như LSMinimumSystemVersion trong Info.plist; bản Go hiện nay cũng cần từ macOS 13
for arch in arm64 amd64; do
	(cd .. && CGO_ENABLED=1 GOOS=darwin GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "$tmp/$arch" ./cmd/heomay)
done
lipo -create -output "$app/Contents/MacOS/heomay" "$tmp/arm64" "$tmp/amd64"
sed "s/@VERSION@/$version/g" Info.plist > "$app/Contents/Info.plist"
cp heomay.icns ../THIRD-PARTY-LICENSES.txt "$app/Contents/Resources/"
codesign --force --sign - "$app" # chữ ký tạm: thiếu nó thì chip Apple không cho chạy
codesign --verify --strict "$app"

ln -s /Applications "$tmp/dmg/Applications"
rm -f "$dmg"
for try in 1 2 3; do # hdiutil thỉnh thoảng báo "Resource busy", thử lại là được
	hdiutil create -quiet -volname "Lang Heo May" -srcfolder "$tmp/dmg" -format UDZO "$dmg" && break
	rm -f "$dmg"; sleep 5
done
ls -l "$dmg"
