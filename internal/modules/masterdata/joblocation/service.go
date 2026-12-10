package joblocation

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

func (s *Service) List(ctx context.Context, in *ListInput) ([]JobLocationItem, shared.PaginationMeta, error) {
	jl := s.q.JobLocation
	do := jl.WithContext(ctx)

	switch in.Status {
	case "active":
		do = do.Where(jl.IsActive.Is(true))
	case "inactive":
		do = do.Where(jl.IsActive.Is(false))
	}

	if city := strings.TrimSpace(in.City); city != "" {
		do = do.Where(jl.City.Lower().Like("%" + strings.ToLower(city) + "%"))
	}

	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		searchCond := jl.WithContext(ctx).
			Where(jl.Code.Lower().Like(pattern)).
			Or(jl.Name.Lower().Like(pattern)).
			Or(jl.City.Lower().Like(pattern))
		do = do.Where(searchCond)
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page := in.NormalizePage()
	limit := in.NormalizedLimit()

	rows, err := do.
		Order(jl.Name.Asc()).
		Offset(in.Offset()).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]JobLocationItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (JobLocationItem, error) {
	jl := s.q.JobLocation
	row, err := jl.WithContext(ctx).Where(jl.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return JobLocationItem{}, shared.ErrNotFound
		}
		return JobLocationItem{}, err
	}

	return toItem(row), nil
}

func (s *Service) Create(ctx context.Context, in *CreateInput) (JobLocationItem, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return JobLocationItem{}, err
	}

	country := strings.TrimSpace(in.Body.Country)
	if country == "" {
		country = "Indonesia"
	}

	m := &model.JobLocation{
		ID:       id,
		Code:     strings.ToUpper(strings.TrimSpace(in.Body.Code)),
		Name:     strings.TrimSpace(in.Body.Name),
		City:     strings.TrimSpace(in.Body.City),
		Province: normalizeOptionalString(in.Body.Province),
		Country:  country,
		IsActive: true,
	}

	if err := s.q.JobLocation.WithContext(ctx).Create(m); err != nil {
		if shared.IsUniqueViolation(err) {
			return JobLocationItem{}, shared.ErrDuplicate
		}
		return JobLocationItem{}, err
	}

	return toItem(m), nil
}

func (s *Service) Update(ctx context.Context, in *UpdateInput) (JobLocationItem, error) {
	jl := s.q.JobLocation
	updates := make([]field.AssignExpr, 0, 6)

	if in.Body.Code != nil {
		updates = append(updates, jl.Code.Value(strings.ToUpper(strings.TrimSpace(*in.Body.Code))))
	}
	if in.Body.Name != nil {
		updates = append(updates, jl.Name.Value(strings.TrimSpace(*in.Body.Name)))
	}
	if in.Body.City != nil {
		updates = append(updates, jl.City.Value(strings.TrimSpace(*in.Body.City)))
	}
	if in.Body.Province != nil {
		if v := strings.TrimSpace(*in.Body.Province); v == "" {
			updates = append(updates, jl.Province.Null())
		} else {
			updates = append(updates, jl.Province.Value(v))
		}
	}
	if in.Body.Country != nil {
		updates = append(updates, jl.Country.Value(strings.TrimSpace(*in.Body.Country)))
	}
	if in.Body.IsActive != nil {
		updates = append(updates, jl.IsActive.Value(*in.Body.IsActive))
	}

	if len(updates) == 0 {
		return JobLocationItem{}, shared.ErrEmptyUpdate
	}

	res, err := jl.WithContext(ctx).Where(jl.ID.Eq(in.ID)).UpdateSimple(updates...)
	if err != nil {
		if shared.IsUniqueViolation(err) {
			return JobLocationItem{}, shared.ErrDuplicate
		}
		return JobLocationItem{}, err
	}
	if res.RowsAffected == 0 {
		return JobLocationItem{}, shared.ErrNotFound
	}

	return s.GetByID(ctx, in.ID)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	jl := s.q.JobLocation
	res, err := jl.WithContext(ctx).Where(jl.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	if res.RowsAffected == 0 {
		return shared.ErrNotFound
	}
	return nil
}

func normalizeOptionalString(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}
