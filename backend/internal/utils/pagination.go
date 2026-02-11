package utils

type PageRequest struct {
	Current  int `json:"current"`
	PageSize int `json:"pageSize"`
}

type PageResult[T any] struct {
	Records  []T   `json:"records"`
	Total    int64 `json:"total"`
	Current  int   `json:"current"`
	PageSize int   `json:"pageSize"`
}

func NormalizePage(current, size int) (int, int) {
	if current <= 0 {
		current = 1
	}
	if size <= 0 {
		size = 10
	}
	if size > 20 {
		size = 20
	}
	return current, size
}
