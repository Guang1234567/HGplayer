package og

import (
	"context"
	"errors"

	"github.com/beilunyang/openhongguo/sdk"
)

// Play 解析一集的播放地址与解密所需信息。
//
// 加密分集的播放模型会连同 sdk.ErrDRMProtected 一起返回，此时模型照常可用，
// 交给 sdk.ContentKey 本地派生内容密钥；其余错误才直接向上抛出。
func (c *Client) Play(ctx context.Context, vid string) (*PlayInfo, error) {
	if !numericID.MatchString(vid) {
		return nil, inputErrf("集数标识无效")
	}

	pb, err := c.client.ResolvePlayback(ctx, vid, sdk.PlaybackOptions{})
	if err != nil && pb == nil {
		return nil, err
	}
	// 受保护模型的 ErrDRMProtected 属于预期内分支，不视为失败。
	if err != nil && !errors.Is(err, sdk.ErrDRMProtected) {
		return nil, err
	}

	stream, err := pb.Select("")
	if err != nil {
		return nil, err
	}

	info := &PlayInfo{
		Vid:        vid,
		URL:        stream.URL,
		BackupURL:  stream.BackupURL,
		Codec:      stream.Codec,
		Encrypted:  pb.Protected || stream.Protected,
		Definition: stream.Definition,
	}

	if pb.Protected {
		if key, kerr := sdk.ContentKey(pb); kerr == nil {
			info.ContentKey = key.Hex
		}
	}

	if stream.Width != 0 || stream.Height != 0 || stream.Bitrate != 0 || stream.Definition != "" {
		info.VideoMeta = &VideoMeta{
			Definition: stream.Definition,
			VWidth:     stream.Width,
			VHeight:    stream.Height,
			Bitrate:    int(stream.Bitrate),
			CodecType:  stream.Codec,
		}
	}

	return info, nil
}
