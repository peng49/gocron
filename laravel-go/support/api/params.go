package api

import (
	"strconv"
	"strings"

	"go.laravel.com/web"
)

// QueryInt reads an integer query-string parameter.
func QueryInt(r *web.Request, key string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get(key)))
	return v
}

// QueryString reads a trimmed query-string parameter.
func QueryString(r *web.Request, key string) string {
	return strings.TrimSpace(r.URL.Query().Get(key))
}

// PathInt reads an integer route parameter.
func PathInt(r *web.Request, key string) int {
	v, _ := strconv.Atoi(r.PathValue(key))
	return v
}

// Page reads page and page_size and returns page, pageSize, offset.
func Page(r *web.Request) (page, pageSize, offset int) {
	page = QueryInt(r, "page")
	if page <= 0 {
		page = 1
	}
	pageSize = QueryInt(r, "page_size")
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 1000 {
		pageSize = 1000
	}
	return page, pageSize, (page - 1) * pageSize
}

// SplitInts parses a comma-separated list of positive integers.
func SplitInts(value string) []int {
	out := make([]int, 0)
	for _, item := range strings.Split(value, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(item))
		if err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

// ClampStatusFilter converts the legacy 1-based status query to the 0-based
// value stored in the database. A missing status returns -1.
func ClampStatusFilter(r *web.Request) int {
	status := QueryInt(r, "status")
	if status >= 0 {
		status--
	}
	return status
}

// StatusFilter returns the legacy 1-based status query as a nullable 0-based
// model filter.
func StatusFilter(r *web.Request) *int8 {
	status := ClampStatusFilter(r)
	if status < 0 {
		return nil
	}
	value := int8(status)
	return &value
}
