package pagination

type PaginatedResponse[T any] struct {
	Data       []T `json:"data"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
}

func Paginate[T any](items []T, page, limit int) PaginatedResponse[T] {
	total := len(items)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		return PaginatedResponse[T]{
			Data:       []T{},
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: (total + limit - 1) / limit,
		}
	}

	if end > total {
		end = total
	}

	return PaginatedResponse[T]{
		Data:       items[start:end],
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: (total + limit - 1) / limit,
	}

}
