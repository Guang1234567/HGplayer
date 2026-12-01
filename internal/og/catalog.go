package og

import (
	"context"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 目录分类到 SDK 书城频道名的映射。SDK 没有独立的 AI 与热播频道，
// 这两类回落到推荐 / 经典频道，尽量保留前端原有入口。
var categoryChannel = map[string]string{
	"real-drama":  "真人剧",
	"comic-drama": "漫剧",
	"ai-drama":    "推荐",
	"hot-drama":   "经典",
}

// BrowseList 拉取目录一页。genre 筛选参数 SDK 暂不暴露，保留入参以维持接口形状。
func (c *Client) BrowseList(ctx context.Context, category, genre string, page int) (*BrowseResult, error) {
	if strings.TrimSpace(category) == "" {
		return nil, inputErrf("分类标识为空")
	}
	if err := validatePage(page); err != nil {
		return nil, err
	}

	channel := categoryChannel[category]
	if channel == "" {
		channel = "推荐"
	}

	// 发现页的续页游标是上游不透明令牌；前端只回传页码、不保留上一页游标，
	// 因此非首页仍以首页令牌请求（SDK 侧会返回首页内容）。
	pageResult, err := c.client.Discover(ctx, sdk.DiscoverOptions{Channel: channel})
	if err != nil {
		return nil, err
	}

	return &BrowseResult{
		Results: summarizeAll(pageResult.Items),
		Page:    page,
		HasMore: pageResult.HasMore,
	}, nil
}

// Search 按关键词搜索短剧。SDK 搜索游标是偏移量字符串，可由页码直接换算。
func (c *Client) Search(ctx context.Context, keyword string, page int, cursor string) (*SearchResult, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, inputErrf("搜索关键词为空")
	}
	if err := validatePage(page); err != nil {
		return nil, err
	}

	const pageSize = 20
	opts := sdk.SearchOptions{PageSize: pageSize}
	if cursor != "" {
		// 续页沿用上游不透明游标（偏移量），避免按页重算导致漏行或重复。
		opts.Cursor = cursor
	} else {
		opts.Cursor = strconv.Itoa((page - 1) * pageSize)
	}
	pageResult, err := c.client.Search(ctx, keyword, opts)
	if err != nil {
		return nil, err
	}

	return &SearchResult{
		Results: summarizeAll(pageResult.Items),
		Page:    page,
		HasMore: pageResult.HasMore,
		Cursor:  pageResult.Cursor,
	}, nil
}

// summarizeAll 把 SDK 目录行批量映射成前端卡片。
func summarizeAll(items []model.SeriesSummary) []SeriesCard {
	cards := make([]SeriesCard, 0, len(items))
	for _, in := range items {
		cards = append(cards, summarize(in))
	}
	return cards
}

// summarize 映射单行目录卡片。
//
// 目录/搜索行协议不下发标签，卡片 Tags 固定为空数组；标签要进入详情后从
// Series.Rows 的分类/标签行提取（见 series.go）。封面统一改写为公开镜像 jpeg。
func summarize(in model.SeriesSummary) SeriesCard {
	return SeriesCard{
		SeriesID:     in.ID,
		SeriesTitle:  in.Title,
		Cover:        normalizeCover(in.CoverURL),
		EpisodeCount: in.EpisodeCount,
		Description:  in.Description,
		Tags:         []string{},
	}
}
