
# Windows AMD64
$env:GOOS="windows"
$env:GOARCH="amd64"
go build -ldflags="-s -w" -o gitcli-windows-amd64.exe

# Linux AMD64
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -ldflags="-s -w" -o gitcli-linux-amd64

# macOS Intel (amd64)
$env:GOOS="darwin"
$env:GOARCH="amd64"
go build -ldflags="-s -w" -o gitcli-darwin-amd64

# macOS Apple Silicon (arm64)
$env:GOOS="darwin"
$env:GOARCH="arm64"
go build -ldflags="-s -w" -o gitcli-darwin-arm64