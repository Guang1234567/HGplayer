package og

// 本文件的 DTO 是前后端契约的后端镜像，JSON tag 必须与 frontend/src/api/client.ts
// 保持一致；SDK 原生 model 不直接出网，统一在适配层映射到下列结构。

// SeriesCard 是目录中的短剧卡片。
type SeriesCard struct {
	SeriesID     string   `json:"series_id"`
	SeriesTitle  string   `json:"series_title"`
	Cover        string   `json:"cover"`
	EpisodeCount int      `json:"episode_count"`
	Description  string   `json:"description"`
	Tags         []string `json:"tags"`
}

// BrowseResult 是目录的一页结果。
type BrowseResult struct {
	Results []SeriesCard `json:"results"`
	Page    int          `json:"page"`
	HasMore bool         `json:"hasMore"`
}

// SearchResult 是搜索的一页结果。
type SearchResult struct {
	Results []SeriesCard `json:"results"`
	Page    int          `json:"page"`
	HasMore bool         `json:"hasMore"`
	Cursor  string       `json:"cursor,omitempty"`
}

// EpisodeBrief 是分集简要信息。
type EpisodeBrief struct {
	Vid          string `json:"vid"`
	Title        string `json:"title"`
	EpisodeIndex int    `json:"episode_index"`
	PositionSec  int    `json:"position_sec"`
	DurationSec  int    `json:"duration_sec"`
}

// SavedProgress 是本地记录的观看进度。
type SavedProgress struct {
	EpisodeIndex int `json:"episode_index"`
	PositionSec  int `json:"position_sec"`
	DurationSec int `json:"duration_sec"`
}

// SeriesDetail 是剧集详情与分集列表。
type SeriesDetail struct {
	SeriesID      string         `json:"series_id"`
	SeriesTitle   string         `json:"series_title"`
	Cover         string         `json:"cover"`
	Description   string         `json:"description"`
	Episodes      []EpisodeBrief `json:"episodes"`
	Tags          []string       `json:"tags,omitempty"`
	SavedProgress *SavedProgress `json:"saved_progress,omitempty"`
	IsFavorite    bool           `json:"is_favorite"`
}

// VideoMeta 是视频元信息。
type VideoMeta struct {
	Definition string `json:"definition"`
	VWidth     int    `json:"vwidth"`
	VHeight    int    `json:"vheight"`
	Bitrate    int    `json:"bitrate"`
	CodecType  string `json:"codec_type"`
}

// PlayInfo 是取址结果：媒体代理据此回写片源与解密所需信息。
type PlayInfo struct {
	Vid        string     `json:"vid"`
	URL        string     `json:"url"`
	BackupURL  string     `json:"backup_url,omitempty"`
	Codec      string     `json:"codec"`
	Encrypted  bool       `json:"encrypted"`
	ContentKey string     `json:"content_key,omitempty"`
	VideoMeta  *VideoMeta `json:"video_meta,omitempty"`
	Definition string     `json:"definition,omitempty"`
}

// RankCategory 是榜单分类（全部 / 系列剧 / 漫剧 / 真人剧 / AI剧）。
type RankCategory struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Subs []RankSub `json:"subs"`
}

// RankSub 是分类下的榜单（推荐榜 / 热播榜 / 新剧榜 …）。
type RankSub struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Desc  string            `json:"desc"`
	Panel []RankFilterGroup `json:"panel"`
}

// RankFilterGroup 是榜单的筛选项分组。
type RankFilterGroup struct {
	Key     string             `json:"key"`
	Name    string             `json:"name"`
	Options []RankFilterOption `json:"options"`
}

// RankFilterOption 是筛选项。
type RankFilterOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// RankItem 是榜单条目。
type RankItem struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Cover        string   `json:"cover"`
	EpisodeCount int      `json:"episode_count"`
	Score        float64  `json:"score"`
	Status       string   `json:"status"`
	Badge        string   `json:"badge,omitempty"`
	RankText     string   `json:"rank_text,omitempty"`
	Tags         []string `json:"tags"`
	Cast         []string `json:"cast,omitempty"`
	Intro        string   `json:"intro,omitempty"`
	SubInfo      string   `json:"sub_info,omitempty"`
	Person       bool     `json:"person,omitempty"`
	Upcoming     bool     `json:"upcoming,omitempty"`
	Reserved     bool     `json:"reserved,omitempty"`
}

// RankPage 是榜单的一页。
type RankPage struct {
	Items   []RankItem `json:"items"`
	Cursor  string     `json:"cursor"`
	HasMore bool       `json:"has_more"`
}
