package og

import (
	"net/url"
	"regexp"
	"strings"
)

// signedImageHost 匹配上游签名图片域名，如 p3-reading-sign.fqnovelpic.com。
// 这类地址的封面是 HEIC（image/heic），WebView2/Chromium 无法解码；
// 且 x-signature 覆盖路径与图片模板，客户端不能直接改后缀索要 jpeg/webp（会 403）。
var signedImageHost = regexp.MustCompile(`^p\d+-reading-sign\.fqnovelpic\.com$`)

// mirrorNode 是公开 byteimg 镜像上可服务 jpeg 模板的节点前缀。
//
// 签名 CDN 的节点（p1…p9）与公开镜像节点并非一一对应：实测 p9/p1 等节点在公开
// 镜像上返回 403/405，只有 p3、p6 两个节点能命中同一份对象并输出 jpeg，二者
// 返回字节一致。因此不能沿用签名主机的节点前缀，统一固定到 p3（p6 为备用节点）。
const mirrorNode = "p3"

// coverTemplate 是公开镜像上的 jpeg 缩放模板；服务端会把 HEIC 母版转成 jpeg 下发。
const coverTemplate = "~tplv-shrink:640:0.image"

// normalizeCover 把签名 HEIC 封面改写成公开镜像上的 jpeg 地址。
//
// 上游签名图与公开 byteimg 镜像共用 /novel-pic/<hash> 对象路径；公开镜像不需要
// 签名参数，且默认模板输出 jpeg。无法识别的地址原样返回，避免误伤其它图片源。
func normalizeCover(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	if !signedImageHost.MatchString(u.Host) {
		return raw
	}

	// 路径形如 /novel-pic/<hash>~tplv-....heic，只保留对象 hash。
	rest := strings.TrimPrefix(u.Path, "/novel-pic/")
	if rest == u.Path || rest == "" {
		return raw
	}
	hash := strings.SplitN(rest, "~", 2)[0]
	if hash == "" {
		return raw
	}

	return "https://" + mirrorNode + "-novel.byteimg.com/novel-pic/" + hash + coverTemplate
}
