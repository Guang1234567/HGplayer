// Package og 是 openhongguo SDK 的本地适配层。
//
// 协议签名、匿名设备注册、HTTP 传输与 DRM 密钥派生全部由 SDK 完成；
// 本包只负责把 SDK 原生 model 映射回 HGplayer 既有的前后端契约 DTO，
// 让 server 与媒体代理无需感知 SDK 的类型形状。
package og

import (
	"context"
	"fmt"

	"github.com/beilunyang/openhongguo/adapters"
	"github.com/beilunyang/openhongguo/sdk"

	"hgplayer/internal/logx"
)

// Client 包装 SDK 客户端，对外维持 HGplayer 既有协议方法签名。
type Client struct {
	client *sdk.Client
}

// New 按设备档案文件路径创建适配客户端；logger 可为 nil（不记录 SDK 诊断日志）。
//
// profilePath 指向 SDK 的匿名档案文件；跨运行沿用同一档案，避免每次启动都换设备。
func New(profilePath string, logger *logx.Logger) (*Client, error) {
	opts := sdk.Options{DeviceResets: sdk.Int(2)}
	if logger != nil {
		opts.Logger = &sdkLogger{l: logger}
	}
	client, err := adapters.NewClient(profilePath, opts)
	if err != nil {
		return nil, fmt.Errorf("初始化协议客户端：%w", err)
	}
	return &Client{client: client}, nil
}

// ResetDevice 丢弃当前匿名设备并注册一台新设备。
// 取址被限流 / 设备被拒、需要换一台身份重试时调用；SDK 会把新档案写回 ProfileStore。
func (c *Client) ResetDevice(ctx context.Context) error {
	return c.client.ResetDevice(ctx)
}

// sdkLogger 把 logx.Logger 适配成 sdk.Logger。
type sdkLogger struct {
	l *logx.Logger
}

// Printf 实现 sdk.Logger。
func (s *sdkLogger) Printf(format string, args ...any) {
	s.l.Info(fmt.Sprintf(format, args...))
}
