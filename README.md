# PhoneTool

Fast, lightweight PC companion, system monitor, and macro deck.

## Project Structure

```
├── main.go                          # Go server entry point
├── go.mod                           # Module definition
├── go.sum                           # Dependencies
├── phonetool.json                   # Config (PIN, port, grid)
├── Makefile                         # Single-command build
├── build.sh                         # Linux/macOS build
├── build.bat                        # Windows build
├── PROGRESS.md                      # Completion tracker
└── README.md                        # You are here

### Build Scripts
| Script | Platform | Purpose |
|--------|----------|---------|
| `Makefile` | Cross | `go build` |
| `build.sh` | Linux/macOS | Compile Go + APK |
| `build.bat` | Windows | Compile Go exe |

### CI/CD (GitHub Actions)
`.github/workflows/build.yml` automatically builds:
- ✅ `dist/phonetool-windows-amd64.exe`
- ✅ `dist/phonetool-windows-arm64.exe`
- ✅ `dist/phonetool-linux-amd64`
- ✅ `dist/phonetool-linux-arm64`
- ✅ `dist/phonetool-macos-amd64`
- ✅ `dist/phonetool-macos-arm64`
- ✅ `PhoneTool-universal.apk` (Android Gradle 7.5)

### Android (Universal Fat APK)
- `android/` directory — full native Java + XML project
- Gradle 7.5 + Android Gradle Plugin 7.4.2
- `compileSdkVersion 33`, `minSdkVersion 16` (Android 4.1 Jelly Bean)
- `armeabi-v7a`, `arm64-v8a`, `x86`, `x86_64` support
- Plain HTTP (`10.0.2.2:8765`) via `network_security_config.xml`
- UDP auto-discovery (`UdpScanner.java` + `MainActivity.java`)

### Go Server
- `CGO_ENABLED=0` pure Go - compiles from single machine
- 4-digit PIN security (`?pin=<PIN>` in URL)
- Native OS control (`internal/oscontrol/`): Windows/macOS/Linux
- UDP auto-discovery responder on port 8766
- HTTP on port 8765 (no SSL cert expiry issues)

### Web Dashboard
- ES5 frontend (`web/`) — zero-framework, legacy-compatible
- Auto-adapts to any screen size (3.5" phones to 13" tablets)
- WebSocket → AJAX XHR fallback for legacy WebViews
- Lite/Pro mode auto-detection based on User-Agent
- High-contrast OLED dark mode (`#000000`)

## Local Build (Go binary only)
```bash
go mod init phonetool
go mod tidy
CGO_ENABLED=0 go build -o phonetool .
```

## License
MIT — open-source, free to modify and redistribute.