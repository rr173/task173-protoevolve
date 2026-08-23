package negotiation

import (
	"sort"
	"strings"
)

// CheckEndpointVersions 校验端点声明的版本区间是否合法（min <= max）。
func CheckEndpointVersions(minMajor, minMinor, maxMajor, maxMinor int) error {
	if minMajor > maxMajor {
		return errRange("min 主版本大于 max 主版本")
	}
	if minMajor == maxMajor && minMinor > maxMinor {
		return errRange("min 次版本大于 max 次版本")
	}
	return nil
}

func errRange(msg string) error {
	return &rangeError{msg: msg}
}

type rangeError struct{ msg string }

func (e *rangeError) Error() string { return "版本区间非法: " + e.msg }

// IsRangeError 判断错误是否为区间错误。
func IsRangeError(err error) bool {
	_, ok := err.(*rangeError)
	return ok
}

// NormalizeCapabilities 去除重复并排序。
func NormalizeCapabilities(caps []string) []string {
	set := make(map[string]bool)
	for _, c := range caps {
		c = strings.TrimSpace(c)
		if c != "" {
			set[c] = true
		}
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}
