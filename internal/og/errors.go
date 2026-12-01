package og

import (
	"errors"
	"fmt"

	"github.com/beilunyang/openhongguo/sdk"
)

// inputError 表示调用方参数错误（与上游失败区分）。
//
// 服务层据此返回 400，上游失败一律 502。区分不依赖错误文本：
// 上游错误的文本里同样可能出现「为空」「无效」字样，字符串匹配会误判。
type inputError struct {
	msg string
}

// Error 实现 error 接口。
func (e inputError) Error() string { return e.msg }

// inputErrf 构造调用方参数错误。
func inputErrf(format string, args ...any) error {
	return inputError{msg: fmt.Sprintf(format, args...)}
}

// IsInputError 判断错误是否由调用方参数引起。
//
// 除本地校验错误外，SDK 的无效选项 / 参数错误哨兵也归入此类，便于服务层统一返回 400。
func IsInputError(err error) bool {
	var target inputError
	return errors.As(err, &target) ||
		errors.Is(err, sdk.ErrInvalidOptions) ||
		errors.Is(err, sdk.ErrParamInvalid)
}
