# open_DevTools.ps1
# PowerShell 包装器：核心逻辑在同目录 open_DevTools.js，由 Node 运行。
# 默认浏览器可执行文件在本 wrapper 内指定（可改成 Chrome 的 chrome.exe）。
#
# 前提：hgplayer.exe 启动时带了 --remote-debugging-port=9222。
# 本项目由 FRONTEND_DEVSERVER_URL 环境变量非空触发该参数（见 main.go），
# 生产构建不设置该变量，因此发布版本没有调试端口。
#
# 用法：
#   .\open_DevTools.ps1
#   .\open_DevTools.ps1 -BrowserExecute 'C:\...\chrome.exe'
#   .\open_DevTools.ps1 -RemoteFrontend
#   .\open_DevTools.ps1 -Port 9222

param(
    [int]$Port = 9222,
    # 默认 Edge；换 Chrome 时改为 chrome.exe 的完整路径。
    [string]$BrowserExecute = 'D:\Applications\Microsoft\Edge\Application_156\msedge.exe',
    #[string]$BrowserExecute ='D:\Applications\Google\Chrome\Application\chrome.exe',
    # 使用接口返回的 devtoolsFrontendUrl；不指定时走本地引导页。
    [switch]$RemoteFrontend
)

$ErrorActionPreference = 'Stop'

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$jsPath = Join-Path $scriptDir 'open_DevTools.js'

$nodeArgs = @($jsPath, '--port', $Port, '--browser-execute', $BrowserExecute)
if ($RemoteFrontend) {
    $nodeArgs += '--remote-frontend'
}

node @nodeArgs
exit $LASTEXITCODE
