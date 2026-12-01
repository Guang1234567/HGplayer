package og

import (
	"errors"
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func TestParseScore(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"", 0},
		{"2550万热度", 2550 * 1e4},
		{"998万推荐", 998 * 1e4},
		{"998", 998},
		{"平台推荐", 0},
	}
	for _, tc := range cases {
		if got := parseScore(tc.in); got != tc.want {
			t.Errorf("parseScore(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	in := model.SeriesSummary{
		ID:          "123",
		Title:       "剧名",
		CoverURL:    "http://example/cover",
		EpisodeCount: 24,
		Description: "简介",
	}
	got := summarize(in)
	if got.SeriesID != "123" || got.SeriesTitle != "剧名" || got.Cover != "http://example/cover" ||
		got.EpisodeCount != 24 || got.Description != "简介" {
		t.Fatalf("unexpected card: %+v", got)
	}
}

func TestIsInputError(t *testing.T) {
	if !IsInputError(inputErrf("bad input")) {
		t.Fatal("本地输入错误应被识别为输入错误")
	}
	if IsInputError(errors.New("上游失败")) {
		t.Fatal("普通上游错误不应识别为输入错误")
	}
}

func TestNormalizeCover(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "签名 heic 改写为公开 jpeg 镜像",
			in:   "https://p3-reading-sign.fqnovelpic.com/novel-pic/abc123~tplv-aifit:400:0.heic?lk3s=k&x-expires=1801321753&x-signature=xyz%3D",
			want: "https://p3-novel.byteimg.com/novel-pic/abc123~tplv-shrink:640:0.image",
		},
		{
			name: "签名节点不沿用，固定到镜像 p3",
			in:   "https://p6-reading-sign.fqnovelpic.com/novel-pic/def456~tplv-x:400:0.heic?x-signature=abc",
			want: "https://p3-novel.byteimg.com/novel-pic/def456~tplv-shrink:640:0.image",
		},
		{
			name: "签名 p9 节点改写到 p3 镜像",
			in:   "https://p9-reading-sign.fqnovelpic.com/novel-pic/db7268a8e4f5fa63152334ae651b373b~tplv-aifit:400:0.heic?x-signature=abc",
			want: "https://p3-novel.byteimg.com/novel-pic/db7268a8e4f5fa63152334ae651b373b~tplv-shrink:640:0.image",
		},
		{
			name: "已是公开 jpeg 保持不变",
			in:   "https://p3-novel.byteimg.com/novel-pic/ghi789~tplv-shrink:640:0.image",
			want: "https://p3-novel.byteimg.com/novel-pic/ghi789~tplv-shrink:640:0.image",
		},
		{
			name: "空地址返回空",
			in:   "   ",
			want: "",
		},
		{
			name: "非签名域名原样返回",
			in:   "https://example.com/pic.png",
			want: "https://example.com/pic.png",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeCover(tc.in); got != tc.want {
				t.Errorf("normalizeCover() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractTags(t *testing.T) {
	rows := []model.InfoRow{
		{Kind: model.InfoSeasonOrder, Text: "第1季"},
		{Kind: model.InfoCategory, Text: "奇幻"},
		{Kind: model.InfoCategory, Text: "奇幻爱情"},
		{Kind: model.InfoCategory, Text: "奇幻"}, // 重复应去重
		{Kind: model.InfoPlotTag, Text: "先婚后爱"},
		{Kind: model.InfoTags, Text: "逆袭"},
		{Kind: model.InfoTwoActors, Text: "角色·A B"},
	}
	got := extractTags(rows)
	want := []string{"奇幻", "奇幻爱情", "先婚后爱", "逆袭"}
	if len(got) != len(want) {
		t.Fatalf("tags = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tags[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if extractTags(nil) != nil {
		t.Fatal("无标签时应返回 nil")
	}
}
