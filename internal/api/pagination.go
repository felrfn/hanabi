package api

import (
	"net/http"
	"strconv"

	"github.com/felrfn/hanabi/pkg/models"
)

func parsePagination(r *http.Request, defaultSize int) (int, int, int) {
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}
	pageSize := defaultSize
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if pageSize < 1 {
		pageSize = defaultSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func paginationInfo(page, pageSize, total int) models.Pagination {
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return models.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}
}
