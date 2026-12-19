package util

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type DataEnvelope struct {
	Data any `json:"data"`
}

type PageMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedEnvelope struct {
	Data any      `json:"data"`
	Meta PageMeta `json:"meta"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, DataEnvelope{Data: data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, DataEnvelope{Data: data})
}

func Paginated(c *gin.Context, data any, page, pageSize, total int) {
	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	c.JSON(http.StatusOK, PaginatedEnvelope{
		Data: data,
		Meta: PageMeta{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// HandleError maps domain errors to safe HTTP status codes and logs internal errors.
func HandleError(c *gin.Context, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		status := mapDomainErrorToStatus(appErr.Err)
		c.JSON(status, ErrorEnvelope{
			Error: ErrorBody{
				Code:    appErr.Code,
				Message: appErr.Message,
			},
		})
		return
	}

	switch {
	case errors.Is(err, domain.ErrValidation):
		c.JSON(http.StatusBadRequest, ErrorEnvelope{Error: ErrorBody{Code: "VALIDATION_ERROR", Message: err.Error()}})
	case errors.Is(err, domain.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, ErrorEnvelope{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "Authentication required"}})
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrInactive):
		c.JSON(http.StatusForbidden, ErrorEnvelope{Error: ErrorBody{Code: "FORBIDDEN", Message: "Access denied"}})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, ErrorEnvelope{Error: ErrorBody{Code: "NOT_FOUND", Message: "Resource not found"}})
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, ErrorEnvelope{Error: ErrorBody{Code: "CONFLICT", Message: "Resource already exists"}})
	default:
		slog.Error("unhandled server error", "path", c.FullPath(), "method", c.Request.Method, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorEnvelope{
			Error: ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "An unexpected internal error occurred",
			},
		})
	}
}

func mapDomainErrorToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrInactive):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
