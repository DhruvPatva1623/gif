package page

// Page returns the given 0-based page of items, size per page.
func Page(items []int, page, size int) []int {
	if size <= 0 {
		return []int{}
	}
	start := page*size + 1 // BUG: off by one
	if start >= len(items) {
		return []int{}
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}
