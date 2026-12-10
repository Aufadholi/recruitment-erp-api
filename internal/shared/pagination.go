package shared

import (
	"github.com/google/uuid"
)

type IDPathInput struct {
	ID uuid.UUID `param:"id" validate:"required,uuid"`
}

type ListQuery struct {
	Search string `query:"search" doc:"Filter by keyword"`
	Status string `query:"status" default:"active" enum:"active,inactive,all" doc:"Filter by active status"`
	Page   int    `query:"page" default:"1" minimum:"1" doc:"Page number"`
	Limit  int    `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Items per page"`
}

func (q *ListQuery) NormalizePage() int {
	if q.Page < 1 {
		return 1
	}
	return q.Page
}

func (q *ListQuery) NormalizedLimit() int {
	if q.Limit < 1 {
		return 20
	}
	if q.Limit > 100 {
		return 100
	}
	return q.Limit
}

func (q *ListQuery) Offset() int {
	return (q.NormalizePage() - 1) * q.NormalizedLimit()
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int64 `json:"total_pages"`
}

type PaginatedBody[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

type ListOutput[T any] struct {
	Body PaginatedBody[T] `json:"body"`
}

func NewPaginationMeta(page, limit int, total int64) PaginationMeta {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	var totalPages int64
	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalItems: total,
		TotalPages: totalPages,
	}
}

func NewListOutput[T any](items []T, meta PaginationMeta) *ListOutput[T] {
	if items == nil {
		items = make([]T, 0)
	}

	return &ListOutput[T]{
		Body: PaginatedBody[T]{
			Data: items,
			Meta: meta,
		},
	}
}
