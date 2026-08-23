package application

type Page struct {
	Number  int  `json:"page"`
	Size    int  `json:"size"`
	Total   int  `json:"total"`
	HasNext bool `json:"has_next"`
}

func NormalizePage(page, size int) Page {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return Page{Number: page, Size: size}
}
func Paginate[T any](items []T, page Page) ([]T, Page) {
	page.Total = len(items)
	start := (page.Number - 1) * page.Size
	if start >= len(items) {
		page.HasNext = false
		return []T{}, page
	}
	end := start + page.Size
	if end > len(items) {
		end = len(items)
	}
	page.HasNext = end < len(items)
	return items[start:end], page
}
