package og

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// RankPanel 拉取榜单的分类 / 子榜目录。
//
// SDK 的 ShortRank 给出内容目录及其子榜；筛选项分组来自 ShortFilterPanel。
// 各子榜共用同一组默认筛选项（SDK 未按子榜细分），与旧实现的逐榜筛选存在差异。
func (c *Client) RankPanel(ctx context.Context) ([]RankCategory, error) {
	res, err := c.client.ShortRank(ctx, sdk.ShortRankQuery{Content: "all"})
	if err != nil {
		return nil, err
	}

	filterGroups := c.filterGroups(ctx)

	categories := make([]RankCategory, 0, len(res.Contents))
	for _, content := range res.Contents {
		subs := make([]RankSub, 0, len(content.Boards))
		for _, board := range content.Boards {
			subs = append(subs, RankSub{
				ID:    board.ID,
				Name:  board.Name,
				Panel: filterGroups,
			})
		}
		categories = append(categories, RankCategory{
			ID:   content.ID,
			Name: content.Name,
			Subs: subs,
		})
	}

	if len(categories) == 0 {
		return nil, fmt.Errorf("榜单分类为空")
	}
	return categories, nil
}

// Rank 拉取榜单一页。selections 中的 rank / rank_sub 对应 SDK 的 Content / Board；
// cursor 是前端原样回传的不透明游标。
func (c *Client) Rank(ctx context.Context, selections map[string]string, cursor string) (*RankPage, error) {
	res, err := c.client.ShortRank(ctx, sdk.ShortRankQuery{
		Content: selections["rank"],
		Board:   selections["rank_sub"],
		Cursor:  cursor,
	})
	if err != nil {
		return nil, err
	}

	items := make([]RankItem, 0, len(res.Items))
	for _, in := range res.Items {
		items = append(items, mapRankItem(in))
	}

	return &RankPage{
		Items:   items,
		Cursor:  res.Cursor,
		HasMore: res.HasMore,
	}, nil
}

// filterGroups 读取默认筛选行；失败时返回 nil（不阻断榜单目录）。
func (c *Client) filterGroups(ctx context.Context) []RankFilterGroup {
	rows, err := c.client.ShortFilterPanel(ctx, "")
	if err != nil {
		return nil
	}
	groups := make([]RankFilterGroup, 0, len(rows))
	for _, row := range rows {
		options := make([]RankFilterOption, 0, len(row.Options))
		for _, opt := range row.Options {
			options = append(options, RankFilterOption{ID: opt.Value, Name: opt.Name})
		}
		groups = append(groups, RankFilterGroup{
			Key:     row.Key,
			Name:    row.Name,
			Options: options,
		})
	}
	return groups
}

// mapRankItem 映射单行榜单；演员行没有剧集 ID，改用 actor: 前缀标识。
func mapRankItem(in model.RankItem) RankItem {
	item := RankItem{
		Title:        in.Title,
		Cover:        normalizeCover(in.CoverURL),
		EpisodeCount: in.EpisodeCount,
		Score:        parseScore(in.Score),
		RankText:     in.Score,
		Intro:        in.Intro,
		Person:       in.ActorID != "" || in.UserID != "",
		Upcoming:     in.SeriesID != "" && in.EpisodeCount == 0,
	}

	if in.SeriesID != "" {
		item.ID = in.SeriesID
	} else {
		if in.UserID != "" {
			item.ID = "actor:" + in.UserID
		} else if in.ActorID != "" {
			item.ID = "actor:" + in.ActorID
		}
	}

	if in.EpisodeCount > 0 {
		item.Status = fmt.Sprintf("全%d集", in.EpisodeCount)
	}
	return item
}

// parseScore 从 "2550万热度" 这类热度文本里解析数值，支持万 / 亿量级换算。
func parseScore(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
		i++
	}
	if i == 0 {
		return 0
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0
	}
	switch rest := s[i:]; {
	case strings.HasPrefix(rest, "亿"):
		v *= 1e8
	case strings.HasPrefix(rest, "万"):
		v *= 1e4
	}
	return v
}
