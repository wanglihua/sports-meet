package sort_order

import (
	"strings"
)

const asc = "ascending"
const desc = "descending"

// Ascending 只有明确asc时，才是asc, 其他的都是 desc; 不提供 asc desc 的时候，也是默认 desc
func Ascending(dir string) bool {
	dir = strings.TrimSpace(dir)
	return strings.EqualFold(dir, asc)
}

// Descending 只有明确desc时，才是desc, 其他的都是 asc; 不提供 asc desc 的时候，也是默认 asc
func Descending(dir string) bool {
	dir = strings.TrimSpace(dir)
	return strings.EqualFold(dir, desc)
}
