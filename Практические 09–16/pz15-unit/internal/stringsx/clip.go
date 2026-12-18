package stringsx

// Clip returns at most limit Unicode code points.
func Clip(value string, limit int) string {
	if limit <= 0 {
		return ""
	}
	for offset := range value {
		if limit == 0 {
			return value[:offset]
		}
		limit--
	}
	return value
}
