# build_and_run.ps1
# 开发模式一键启动：后台起 vite dev server(9245) → 编译 Go 后端 → 运行 hgplayer.exe → 打开 DevTools。
#
# 路径全部基于本脚本位置推导，不写死绝对路径；go / npm 依赖 PATH
# （go 由 mise shim 提供，npm 随 node runtime 提供）。
#
# 调试端口默认 9222；如需改成 9333，取消下面两行注释，并把 open_DevTools.ps1 的 -Port 一并改掉。

$ErrorActionPreference = 'Stop'

function Get-ProcessIdByPort {
    param(
        [Parameter(Mandatory=$true)]
        [int]$Port
    )

    # 端口无监听者时 Get-NetTCPConnection 会报 "No objects found"，
    # 这里静默处理并返回 $null，由调用方判空，避免脚本中断。
    $conn = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue
    if (-not $conn) { return $null }
    return @($conn.OwningProcess)[0]
}

function Stop-ProcessByPort {
    param(
        [Parameter(Mandatory=$true)]
        [int]$Port
    )

    $processId = Get-ProcessIdByPort -Port $Port
    if ($processId) {
        Stop-Process -Force -Id $processId
        Write-Host "已停止端口 $Port 的进程 $processId"
    }
}

# 项目根目录（scripts 的上一级）。
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$frontendDir = Join-Path $root 'frontend'
$binDir = Join-Path $root 'bin'
$exe = Join-Path $binDir 'hgplayer.exe'

# 开发模式环境变量：非空时 main.go 才给 WebView2 加远程调试端口。
$vitePort = 9245
$env:FRONTEND_DEVSERVER_URL = "http://localhost:$vitePort"
$env:HGPLAYER_DEBUG_PORT = 9222

if (-not (Test-Path $binDir)) {
    New-Item -ItemType Directory -Path $binDir | Out-Null
}

# 1. 后台启动 vite dev server（前台阻塞会导致后续步骤不执行，这里改为后台并等待就绪）。
Stop-ProcessByPort -Port $vitePort
#Start-Process -FilePath 'npm.cmd' `
#    -ArgumentList @('run', 'dev', '--', '--port', $vitePort, '--strictPort', '--host', '127.0.0.1') `
#    -WorkingDirectory $frontendDir `
#    -NoNewWindow #`
    #-RedirectStandardOutput NUL

$npmScript = (Get-Command npm.ps1).Source
Start-Process -FilePath 'pwsh.exe' `
    -ArgumentList @(
        '-NoProfile',
        '-ExecutionPolicy', 'Bypass',
        '-File', $npmScript,
        'run', 'dev', '--', '--port', $vitePort, '--strictPort', '--host', '127.0.0.1'
    ) `
    -WorkingDirectory $frontendDir `
    -NoNewWindow #`
    #-RedirectStandardOutput NUL


# 等待 vite 就绪（最多约 20 秒）。
$ready = $false
for ($i = 0; $i -lt 40; $i++) {
    try {
        Invoke-WebRequest -Uri "http://127.0.0.1:$vitePort" -TimeoutSec 1 -UseBasicParsing | Out-Null
        $ready = $true
        break
    } catch {
        Start-Sleep -Milliseconds 500
    }
}
if (-not $ready) {
    Write-Error "vite dev server 未在 $vitePort 就绪，请先在 frontend 目录执行 npm ci 安装依赖。"
    exit 1
}

$viteProcessId = Get-ProcessIdByPort -Port $vitePort

# 2. 编译 Go 后端（工作目录为项目根，go.mod 所在）。
Push-Location $root
try {
    go build -buildvcs=false "-gcflags=all=-N -l" -o $exe .
} finally {
    Pop-Location
}

# 3. 运行桌面应用（子进程继承上面设置的环境变量）。
$app = Start-Process -FilePath $exe -WorkingDirectory $root -PassThru

# 等待 webview2 dev tools 服务 就绪（最多约 20 秒）。
$ready = $false
for ($i = 0; $i -lt 40; $i++) {
    try {
        Invoke-WebRequest -Uri "http://127.0.0.1:$env:HGPLAYER_DEBUG_PORT/json/list" -TimeoutSec 1 -UseBasicParsing | Out-Null
        $ready = $true
        break
    } catch {
        Start-Sleep -Milliseconds 500
    }
}
if (-not $ready) {
    Write-Error "hgplayer 内置的 WebView2 远程调试端口 $env:HGPLAYER_DEBUG_PORT 未就绪，请先启动应用."
    exit 1
}

# 4. 打开 DevTools 附加界面（同目录包装器）。
& (Join-Path $PSScriptRoot 'open_DevTools.ps1') -Port $env:HGPLAYER_DEBUG_PORT -BrowserExecute 'D:\Applications\Google\Chrome\Application\chrome.exe'

Write-Host "vite PID: $($viteProcessId)"
Write-Host "hgplayer PID: $($app.Id)"
Write-Host "关闭应用后，vite 后台进程需手动结束（Stop-Process -Force -Id $($app.Id) ; Stop-Process -Force -Id $($viteProcessId)，或直接关闭对应 node 进程）。`n`n"
