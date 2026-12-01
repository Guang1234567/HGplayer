package og

import "regexp"

// numericID 匹配红果短剧 / 分集的纯数字标识。
var numericID = regexp.MustCompile(`^\d{1,30}$`)

// maxPage 是列表分页允许的最大页码，避免把非法页码直接透传给上游。
const maxPage = 50

// validatePage 校验页码范围；越界属于调用方参数错误。
func validatePage(page int) error {
	if page < 1 || page > maxPage {
		return inputErrf("页码无效")
	}
	return nil
}
