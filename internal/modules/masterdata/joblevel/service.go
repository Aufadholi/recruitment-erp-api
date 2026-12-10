package joblevel

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gen/field"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/shared"
)

type Service struct {
	q *query.Query
}

func NewService(q *query.Query) *Service {
	return &Service{q: q}
}

func (s *Service) List(ctx context.Context, in *ListInput) ([]JobLevelItem, shared.PaginationMeta, error) {
	jl := s.q.JobLevel
	do := jl.WithContext(ctx)

	switch in.Status {
	case "active":
		do = do.Where(jl.IsActive.Is(true))
	case "inactive":
		do = do.Where(jl.IsActive.Is(false))
	}

	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		searchCond := jl.WithContext(ctx).
			Where(jl.Code.Lower().Like(pattern)).
			Or(jl.Name.Lower().Like(pattern))
		do = do.Where(searchCond)
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page := in.NormalizePage()
	limit := in.NormalizedLimit()

	rows, err := do.
		Order(jl.RankOrder.Asc(), jl.Name.Asc()).
		Offset(in.Offset()).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]JobLevelItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (JobLevelItem, error) {
	jl := s.q.JobLevel
	row, err := jl.WithContext(ctx).Where(jl.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return JobLevelItem{}, shared.ErrNotFound
		}
		return JobLevelItem{}, err
	}

	return toItem(row), nil
}

func (s *Service) Create(ctx context.Context, in *CreateInput) (JobLevelItem, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return JobLevelItem{}, err
	}

	m := &model.JobLevel{
		ID:        id,
		Code:      strings.ToUpper(strings.TrimSpace(in.Body.Code)),
		Name:      strings.TrimSpace(in.Body.Name),
		RankOrder: in.Body.RankOrder,
		IsActive:  true,
	}

	if err := s.q.JobLevel.WithContext(ctx).Create(m); err != nil {
		if shared.IsUniqueViolation(err) {
			return JobLevelItem{}, shared.ErrDuplicate
		}
		return JobLevelItem{}, err
	}

	return toItem(m), nil
}

func (s *Service) Update(ctx context.Context, in *UpdateInput) (JobLevelItem, error) {
	jl := s.q.JobLevel
	updates := make([]field.AssignExpr, 0, 4)

	if in.Body.Code != nil {
		updates = append(updates, jl.Code.Value(strings.ToUpper(strings.TrimSpace(*in.Body.Code))))
	}
	if in.Body.Name != nil {
		updates = append(updates, jl.Name.Value(strings.TrimSpace(*in.Body.Name)))
	}
	if in.Body.RankOrder != nil {
		updates = append(updates, jl.RankOrder.Value(*in.Body.RankOrder))
	}
	if in.Body.IsActive != nil {
		updates = append(updates, jl.IsActive.Value(*in.Body.IsActive))
	}

	if len(updates) == 0 {
		return JobLevelItem{}, shared.ErrEmptyUpdate
	}

	res, err := jl.WithContext(ctx).Where(jl.ID.Eq(in.ID)).UpdateSimple(updates...)
	if err != nil {
		if shared.IsUniqueViolation(err) {
			return JobLevelItem{}, shared.ErrDuplicate
		}
		return JobLevelItem{}, err
	}
	if res.RowsAffected == 0 {
		return JobLevelItem{}, shared.ErrNotFound
	}

	return s.GetByID(ctx, in.ID)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	jl := s.q.JobLevel
	res, err := jl.WithContext(ctx).Where(jl.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	if res.RowsAffected == 0 {
		return shared.ErrNotFound
	}
	return nil
}
