package util

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type ListQuery struct {
	Page     int
	PageSize int
	Search   string
	SortBy   string
	SortDir  string
}

func ParseListQuery(c *gin.Context, defaultSort string) ListQuery {
	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	pageSize := 10
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}
	sortBy := c.DefaultQuery("sort_by", defaultSort)
	sortDir := c.DefaultQuery("sort_dir", "desc")
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}
	return ListQuery{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		SortBy:   sortBy,
		SortDir:  sortDir,
	}
}
