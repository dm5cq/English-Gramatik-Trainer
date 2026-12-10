#!/bin/sh
# Baut alle Programme neu (Go 1.22 oder neuer nötig). Ergebnis im Ordner download/
set -e
cd "$(dirname "$0")"
mkdir -p download
export CGO_ENABLED=0
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o download/TenseTrainer-Windows.exe .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o download/TenseTrainer-Server-Windows.exe .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o download/TenseTrainer-Linux-x64 .
GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o download/TenseTrainer-Linux-arm64 .
# macOS-App (Apple Silicon + Intel) als .app-Paket
APP=build/TenseTrainer.app
rm -rf build && mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o build/tt-arm64 .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o build/tt-amd64 .
cat > "$APP/Contents/MacOS/TenseTrainer" <<'SH'
#!/bin/sh
DIR="$(cd "$(dirname "$0")" && pwd)"
if [ "$(uname -m)" = "arm64" ]; then exec "$DIR/tt-arm64"; else exec "$DIR/tt-amd64"; fi
SH
chmod +x "$APP/Contents/MacOS/TenseTrainer"
mv build/tt-arm64 build/tt-amd64 "$APP/Contents/MacOS/"
cat > "$APP/Contents/Info.plist" <<'PL'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>TenseTrainer</string>
<key>CFBundleDisplayName</key><string>TenseTrainer</string>
<key>CFBundleIdentifier</key><string>de.kaiser-burghausen.tensetrainer</string>
<key>CFBundleVersion</key><string>1.0</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>CFBundleExecutable</key><string>TenseTrainer</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSMinimumSystemVersion</key><string>11.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PL
cp icons/icon.icns "$APP/Contents/Resources/icon.icns"
(cd build && rm -f ../download/TenseTrainer-macOS.zip && zip -qry ../download/TenseTrainer-macOS.zip TenseTrainer.app)
rm -rf build
ls -lh download
