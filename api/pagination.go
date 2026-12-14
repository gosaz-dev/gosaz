package api

import (
	"net/http"
	"net/url"
	"strconv"

	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

// Pagination provides pagination functionality for API responses.
// A page_size above the configured maximum is clamped to the maximum.
type Pagination struct {
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	TotalCount int  `json:"total_count"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_previous"`
	NextPage   *int `json:"next_page,omitempty"`
	PrevPage   *int `json:"previous_page,omitempty"`
}

// PaginatedResponse wraps data with pagination info
type PaginatedResponse struct {
	Count    int         `json:"count"`
	Next     *string     `json:"next,omitempty"`
	Previous *string     `json:"previous,omitempty"`
	Results  interface{} `json:"results"`
}

// ParsePaginationParams extracts pagination parameters from an HTTP request.
// It returns page number, page size, and calculated offset.
// Invalid values are replaced with defaults. A page_size above the configured
// maximum is clamped to the maximum (MaxPageSize).
func ParsePaginationParams(r *http.Request, defaultPageSize int) (page, pageSize, offset int) {
	page = gosazhttp.GetQueryInt(r, "page", 1)
	pageSize = gosazhttp.GetQueryInt(r, "page_size", defaultPageSize)

	// Validate page
	if page < 1 {
		page = 1
	}

	// Validate page size
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	maxPageSize := 100
	if s := GetSettings(); s != nil && s.MaxPageSize > 0 {
		maxPageSize = s.MaxPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	offset = (page - 1) * pageSize
	return page, pageSize, offset
}

// GetPaginationParams extracts pagination parameters from request.
// A page_size above the configured maximum is clamped to the maximum.
//
// Deprecated: Use ParsePaginationParams() for clarity (parsing vs getting).
// GetPaginationParams will be removed in v3.0.
// Migration:
//
//	// Old
//	page, size, offset := api.GetPaginationParams(r, 20)
//	// New
//	page, size, offset := api.ParsePaginationParams(r, 20)
func GetPaginationParams(r *http.Request, defaultPageSize int) (page, pageSize, offset int) {
	return ParsePaginationParams(r, defaultPageSize)
}

// NewPagination creates a new Pagination instance
func NewPagination(page, pageSize, totalCount int) *Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 1
	}
	if totalCount < 0 {
		totalCount = 0
	}
	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + pageSize - 1) / pageSize // Ceiling division
	}

	var nextPage, prevPage *int
	hasNext := page < totalPages
	hasPrev := page > 1

	if hasNext {
		next := page + 1
		nextPage = &next
	}
	if hasPrev {
		prev := page - 1
		prevPage = &prev
	}

	return &Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: totalCount,
		TotalPages: totalPages,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
		NextPage:   nextPage,
		PrevPage:   prevPage,
	}
}

// pageURL returns an absolute URL for the current request with page and page_size replaced.
func pageURL(r *http.Request, page, pageSize int) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	q := r.URL.Query()
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))

	return (&url.URL{
		Scheme:   scheme,
		Host:     r.Host,
		Path:     r.URL.Path,
		RawQuery: q.Encode(),
	}).String()
}

// BuildPaginatedResponse creates a paginated response
func BuildPaginatedResponse(r *http.Request, results interface{}, totalCount, page, pageSize int) *PaginatedResponse {
	var next, previous *string
	pagination := NewPagination(page, pageSize, totalCount)

	if pagination.HasNext {
		nextURL := pageURL(r, *pagination.NextPage, pageSize)
		next = &nextURL
	}
	if pagination.HasPrev {
		prevURL := pageURL(r, *pagination.PrevPage, pageSize)
		previous = &prevURL
	}

	return &PaginatedResponse{
		Count:    totalCount,
		Next:     next,
		Previous: previous,
		Results:  results,
	}
}

// PaginationStyle selects the pagination strategy for a ViewSet.
type PaginationStyle int

const (
	// PaginationAuto uses LimitOffset when ?limit= or ?offset= is present, otherwise PageNumber.
	PaginationAuto PaginationStyle = iota
	// PaginationPageNumber uses ?page= and ?page_size=.
	PaginationPageNumber
	// PaginationLimitOffset uses ?limit= and ?offset=.
	PaginationLimitOffset
)

// ParseLimitOffsetParams extracts limit and offset parameters from an HTTP request.
// Limit is clamped to [1, MaxPageSize]; negative offsets clamp to 0.
func ParseLimitOffsetParams(r *http.Request, defaultLimit int) (limit, offset int) {
	if defaultLimit < 1 {
		defaultLimit = 20
	}
	limit = gosazhttp.GetQueryInt(r, "limit", defaultLimit)
	offset = gosazhttp.GetQueryInt(r, "offset", 0)
	if limit < 1 {
		limit = defaultLimit
	}
	maxLimit := 100
	if s := GetSettings(); s != nil && s.MaxPageSize > 0 {
		maxLimit = s.MaxPageSize
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func limitOffsetURL(r *http.Request, limit, offset int) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	q := r.URL.Query()
	q.Set("limit", strconv.Itoa(limit))
	q.Set("offset", strconv.Itoa(offset))
	return (&url.URL{
		Scheme:   scheme,
		Host:     r.Host,
		Path:     r.URL.Path,
		RawQuery: q.Encode(),
	}).String()
}

// BuildLimitOffsetResponse creates a paginated response with limit/offset next and previous links.
func BuildLimitOffsetResponse(r *http.Request, results interface{}, totalCount, limit, offset int) *PaginatedResponse {
	if limit <= 0 {
		limit = 1
	}
	if offset < 0 {
		offset = 0
	}
	var next, previous *string
	if offset < totalCount && totalCount-offset > limit {
		nextURL := limitOffsetURL(r, limit, offset+limit)
		next = &nextURL
	}
	if offset > 0 {
		prevOffset := offset - limit
		if prevOffset < 0 {
			prevOffset = 0
		}
		prevURL := limitOffsetURL(r, limit, prevOffset)
		previous = &prevURL
	}
	return &PaginatedResponse{
		Count:    totalCount,
		Next:     next,
		Previous: previous,
		Results:  results,
	}
}

// SendPaginatedResponse sends a paginated JSON response
func SendPaginatedResponse(w http.ResponseWriter, r *http.Request, results interface{}, totalCount, page, pageSize int) error {
	response := BuildPaginatedResponse(r, results, totalCount, page, pageSize)
	return gosazhttp.SendJSON(w, http.StatusOK, response)
}
