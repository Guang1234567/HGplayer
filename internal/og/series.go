package og

import (
	"context"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// Series 查询剧集详情与分集列表。
//
// localProgress 可为 nil（未观看过）；isFav 表示是否已收藏，二者来自本地档案，
// 不由上游返回。
func (c *Client) Series(ctx context.Context, seriesID string, localProgress *SavedProgress, isFav bool) (*SeriesDetail, error) {
	if !numericID.MatchString(seriesID) {
		return nil, inputErrf("剧目标识无效")
	}

	series, err := c.client.GetSeries(ctx, seriesID)
	if err != nil {
		return nil, err
	}

	episodePage, err := c.client.ListEpisodes(ctx, seriesID, sdk.EpisodeOptions{})
	if err != nil {
		return nil, err
	}

	episodes := make([]EpisodeBrief, 0, len(episodePage.Items))
	for _, in := range episodePage.Items {
		episodes = append(episodes, EpisodeBrief{
			Vid:          in.ID,
			Title:        in.Title,
			EpisodeIndex: in.Number,
			DurationSec:  int(in.Duration / time.Second),
		})
	}

	detail := &SeriesDetail{
		SeriesID:      series.ID,
		SeriesTitle:   series.Title,
		Cover:         normalizeCover(series.CoverURL),
		Description:   series.Description,
		Episodes:      episodes,
		Tags:          extractTags(series.Rows),
		SavedProgress: localProgress,
		IsFavorite:    isFav,
	}

	// 将本地进度对齐到对应分集。
	if localProgress != nil {
		for i := range detail.Episodes {
			if detail.Episodes[i].EpisodeIndex == localProgress.EpisodeIndex {
				detail.Episodes[i].PositionSec = localProgress.PositionSec
				detail.Episodes[i].DurationSec = localProgress.DurationSec
				break
			}
		}
	}
	return detail, nil
}

// tagKinds 是详情次要信息行里可作为标签展示的类型：分类、标签、剧情标签。
// 季序号、演员行、热度状态行不属于标签，这里不收录。
var tagKinds = map[model.InfoKind]bool{
	model.InfoCategory: true,
	model.InfoTags:    true,
	model.InfoPlotTag: true,
}

// extractTags 从详情行里提取去重后的标签文本；没有可用标签时返回 nil。
func extractTags(rows []model.InfoRow) []string {
	seen := make(map[string]struct{}, len(rows))
	tags := make([]string, 0, len(rows))
	for _, row := range rows {
		if !tagKinds[row.Kind] {
			continue
		}
		text := strings.TrimSpace(row.Text)
		if text == "" {
			continue
		}
		if _, ok := seen[text]; ok {
			continue
		}
		seen[text] = struct{}{}
		tags = append(tags, text)
	}
	if len(tags) == 0 {
		return nil
	}
	return tags
}
