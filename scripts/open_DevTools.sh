#!/usr/bin/env sh
# open_DevTools.sh
# sh/bash 包装器：核心逻辑在同目录 open_DevTools.js，由 Node 运行。
# 默认浏览器可执行文件在本 wrapper 内指定；可被命令行 --browser-execute 覆盖。
#
# 前提：hgplayer.exe 启动时带了 --remote-debugging-port=9222。
#
# 用法：
#   ./open_DevTools.sh
#   ./open_DevTools.sh --browser-execute /path/to/chrome
#   ./open_DevTools.sh --remote-frontend --port 9222

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)

# 默认浏览器：Windows(git bash/msys/cygwin) 用 Edge；其它平台留空，
# 由 Node 回退系统 opener（macOS open / Linux xdg-open）。
# 也可用环境变量 BROWSER_EXECUTE 预设。
case "$(uname -s 2>/dev/null)" in
  MINGW*|MSYS*|CYGWIN*)
    BROWSER_EXECUTE="${BROWSER_EXECUTE:-D:/Applications/Microsoft/Edge/Application_156/msedge.exe}"
    ;;
  *)
    BROWSER_EXECUTE="${BROWSER_EXECUTE:-}"
    ;;
esac

exec node "$SCRIPT_DIR/open_DevTools.js" --browser-execute "$BROWSER_EXECUTE" "$@"
