#!/usr/bin/env node
// open_DevTools.js
// 连接 WebView2 远程调试端口（默认 9222），取当前页面 target，
// 用指定浏览器（Edge / Chrome 均可）打开 DevTools 附加界面。
//
// 前提：hgplayer.exe 启动时带了 --remote-debugging-port=9222。
// 本项目由 FRONTEND_DEVSERVER_URL 环境变量非空触发该参数（见 main.go），
// 生产构建不设置该变量，因此发布版本没有调试端口。
//
// 说明：浏览器可执行文件的默认值由 wrapper（.ps1 / .sh）传入，
// 本脚本不内置任何默认浏览器路径。
//
// 用法：
//   node open_DevTools.js --browser-execute <msedge.exe|chrome.exe 路径>
//   node open_DevTools.js --browser-execute <路径> --remote-frontend
//   node open_DevTools.js --port 9222 --browser-execute <路径>

'use strict';

const { spawn } = require('child_process');
const { existsSync } = require('fs');
const path = require('path');

const DEFAULT_PORT = 9222;

// launch.json 里的 ${workspaceFolder} 即本仓库根目录（scripts 的上一级）。
const USER_DATA_DIR = path.resolve(__dirname, '..', 'debug_data', 'devtools_data');

// 与 .vscode/launch.json「前端: Vite Dev (9245)」的 runtimeArgs 保持一致，
// 使 DevTools 附加窗口复用同一份用户数据目录与同样的禁用项。
const BROWSER_ARGS = [
  '--bwsi',
  '--no-first-run',
  '--no-default-browser-check',
  '--disable-extensions',
  //'--enable-automation', // 导致连续两次打开不同url时，第二个url不会在已存在的浏览器进程创建新的标签页
  '--profile-directory=Default',
  '--user-data-dir=' + USER_DATA_DIR,
];

function printHelp() {
  console.log([
    '选项：',
    '  --port, -p <端口>           远程调试端口，默认 9222',
    '  --browser-execute, -b <路径> 浏览器可执行文件（Edge / Chrome 均可）',
    '  --remote-frontend, -r       使用接口返回的 devtoolsFrontendUrl；',
    '                              不指定时走调试端口自带的本地引导页',
    '  --help, -h                  显示帮助',
  ].join('\n'));
}

function parseArgs(argv) {
  const opts = {
    port: DEFAULT_PORT,
    browser: '',
    remoteFrontend: false,
  };

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === '--port' || arg === '-p') {
      opts.port = Number(argv[++i]);
    } else if (arg === '--browser-execute' || arg === '-b') {
      opts.browser = argv[++i];
    } else if (arg === '--remote-frontend' || arg === '-r') {
      opts.remoteFrontend = true;
    } else if (arg === '--help' || arg === '-h') {
      printHelp();
      process.exit(0);
    } else {
      console.error(`未知参数: ${arg}`);
      printHelp();
      process.exit(1);
    }
  }

  if (!Number.isInteger(opts.port) || opts.port <= 0 || opts.port > 65535) {
    console.error(`端口非法: ${opts.port}`);
    process.exit(1);
  }
  return opts;
}

// 拉起浏览器后独立运行，不随本脚本退出。
function openBrowser(browser, url) {
  if (process.platform === 'win32') {
    if (!browser) {
      console.error('未指定浏览器可执行文件：--browser-execute <msedge.exe|chrome.exe 路径>');
      process.exit(1);
    }
    if (!existsSync(browser)) {
      console.error(`找不到浏览器可执行文件：${browser}`);
      process.exit(1);
    }
    spawn(browser, [...BROWSER_ARGS, url], {
      detached: true,
      stdio: 'ignore',
    }).unref();
    return;
  }
  // 非 Windows：显式给了可执行文件就用它，否则回退系统 opener。
  const opener = process.platform === 'darwin' ? 'open' : 'xdg-open';
  const cmd = browser || opener;
  // 仅显式传入 Chromium 系可执行文件时才附加调试参数；系统 opener 不认识这些开关。
  const args = browser ? [...BROWSER_ARGS, url] : [url];
  spawn(cmd, args, { detached: true, stdio: 'ignore' }).unref();
}

async function main() {
  const opts = parseArgs(process.argv.slice(2));

  const listUrl = `http://127.0.0.1:${opts.port}/json/list`;
  let targets;
  try {
    const res = await fetch(listUrl, { signal: AbortSignal.timeout(3000) });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    targets = await res.json();
  } catch (err) {
    console.error(
      `无法连接调试端口 ${opts.port}：请确认 hgplayer.exe 已启动且带 --remote-debugging-port=${opts.port}。\n` +
      `原始错误：${err.message}`,
    );
    process.exit(1);
  }

  const page = targets.find((t) => t.type === 'page');
  if (!page) {
    console.error(`调试列表里没有 type=page 的目标（${listUrl}）。`);
    process.exit(1);
  }

  let targetUrl;
  if (opts.remoteFrontend && page.devtoolsFrontendUrl) {
    targetUrl = page.devtoolsFrontendUrl;
  } else {
    // ws= 参数不带 ws:// 前缀，只写 host:port/path（Chromium inspector 约定）。
    const wsPath = (page.webSocketDebuggerUrl || '').replace(/^ws:\/\/[^/]+/, '');
    targetUrl = `http://127.0.0.1:${opts.port}/devtools/inspector.html?ws=127.0.0.1:${opts.port}${wsPath}`;
  }

  console.log(`target id : ${page.id}`);
  console.log(`page url  : ${page.url}`);
  console.log(`open      : ${targetUrl}`);

  openBrowser(opts.browser, targetUrl);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
