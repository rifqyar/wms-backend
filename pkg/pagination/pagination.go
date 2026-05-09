// Package pagination provides offset-based and cursor-based pagination
// helpers for use across all repository and usecase layers.
package pagination

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultPage    = 1
	DefaultLimit   = 20
	MaxLimit       = 200
)

// Request holds parsed pagination parameters from an HTTP query string.
type Request struct {
	Page   int `json:"page" form:"page"`
	Limit  int `json:"limit" form:"limit"`
}

// Meta carries pagination metadata returned in API responses.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// FromGin extracts and validates pagination parameters from a Gin context.
func FromGin(c *gin.Context) Request {
	page := parseIntParam(c.Query("page"), DefaultPage)
	limit := parseIntParam(c.Query("limit"), DefaultLimit)

	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	return Request{Page: page, Limit: limit}
}

// Offset calculates the SQL OFFSET value.
func (r Request) Offset() int {
	return (r.Page - 1) * r.Limit
}

// NewMeta constructs pagination metadata from a request and total count.
func NewMeta(req Request, total int64) Meta {
	totalPages := 1
	if req.Limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(req.Limit)))
	}
	return Meta{
		Page:       req.Page,
		Limit:      req.Limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    req.Page < totalPages,
		HasPrev:    req.Page > 1,
	}
}

func parseIntParam(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}
