# PRWD 三端一键构建脚本 (PowerShell)
Write-Host "🔨 Building PRWD for all platforms..." -ForegroundColor Cyan

$platforms = @(
    @{ GOOS="windows"; GOARCH="amd64"; Output="skills/windows/prwd/prwd.exe" },
    @{ GOOS="linux";   GOARCH="amd64"; Output="skills/linux/prwd/prwd" },
    @{ GOOS="darwin";  GOARCH="amd64"; Output="skills/darwin/prwd/prwd" }
)

foreach ($p in $platforms) {
    $env:GOOS = $p.GOOS
    $env:GOARCH = $p.GOARCH
    go build -o $p.Output .
    if ($LASTEXITCODE -eq 0) {
        Write-Host "  ✅ $($p.GOOS)/$($p.GOARCH) → $($p.Output)" -ForegroundColor Green
    } else {
        Write-Host "  ❌ $($p.GOOS)/$($p.GOARCH) build failed" -ForegroundColor Red
        exit 1
    }
}

# 恢复本机环境变量
$env:GOOS = "windows"
$env:GOARCH = "amd64"

Write-Host ""
Write-Host "🎉 Done! All binaries:" -ForegroundColor Cyan
Get-ChildItem -Recurse "skills" -Include "prwd","prwd.exe" |
    Select-Object @{N='Platform';E={$_.Directory.Parent.Name}},
                  @{N='Size';E={'{0:N1} MB' -f ($_.Length/1MB)}} |
    Format-Table -AutoSize
