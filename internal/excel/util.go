package excel

// estimateWidth 估算字符串宽度
func estimateWidth(s string) int {
	if s == "" {
		return 0
	}
	width := 0.0
	for _, r := range s {
		if r <= 127 {
			width += 1
		} else {
			width += 2
		}
	}
	return int(width + 0.5)
}

// colIndexToName 将列索引转换为列名
func colIndexToName(i int) string {
	i++
	name := ""
	for i > 0 {
		i--
		name = string(rune('A'+(i%26))) + name
		i /= 26
	}
	return name
}
