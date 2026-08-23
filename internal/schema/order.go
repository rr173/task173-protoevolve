package schema

// AllowedSemanticsOrder 返回语义的展示顺序，用于排序输出。
func AllowedSemanticsOrder() []string {
	return []string{
		"added",
		"optional",
		"required",
		"deprecated",
		"reserved",
	}
}

// SeverityOf 返回语义在兼容性分析中的严格程度（数值越大越严格）。
func SeverityOf(sem string) int {
	switch sem {
	case "reserved":
		return 5
	case "required":
		return 4
	case "deprecated":
		return 3
	case "optional":
		return 2
	case "added":
		return 1
	}
	return 0
}

// IsTransitiveUpgrade 判断语义迁移是否属于"收紧"（新端点要求更多）。
func IsTransitiveUpgrade(from, to string) bool {
	return SeverityOf(to) > SeverityOf(from)
}
