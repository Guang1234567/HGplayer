module hgplayer

go 1.26.0

require (
	github.com/beilunyang/openhongguo v0.0.0-00010101010101-000000000000
	github.com/wailsapp/wails/v3 v3.0.0
)

// 协议层改用 openhongguo SDK；内部模块路径仍沿用上游声明的
// github.com/beilunyang/openhongguo，源码取自个人 fork 的 dev 分支
// （当前 HEAD 快照 1e803d582372，2026-12-01）。需要跟随 dev 更新时，
// 把右侧换成 github.com/Guang1234567/openhongguo dev 后执行 go get -u。
replace github.com/beilunyang/openhongguo => github.com/Guang1234567/openhongguo v0.4.2-0.20261201160038-1e803d582372

require (
	github.com/adrg/xdg v0.5.3 // indirect
	github.com/coder/websocket v1.8.14 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	golang.org/x/sys v0.48.0 // indirect
)
