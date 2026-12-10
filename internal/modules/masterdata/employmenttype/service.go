package employmenttype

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

func (s *Service) List(ctx context.Context, in *ListInput) ([]EmploymentTypeItem, shared.PaginationMeta, error) {
	et := s.q.EmploymentType
	do := et.WithContext(ctx)
	switch in.Status {
	case "active":
		do = do.Where(et.IsActive.Is(true))
	case "inactive":
		do = do.Where(et.IsActive.Is(false))
	}

	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		searchCond := et.WithContext(ctx).
			Where(et.Code.Lower().Like(pattern)).
			Or(et.Name.Lower().Like(pattern))
		do = do.Where(searchCond)
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page := in.NormalizePage()
	limit := in.NormalizedLimit()

	rows, err := do.
		Order(et.Name.Asc()).
		Offset(in.Offset()).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]EmploymentTypeItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (EmploymentTypeItem, error) {
	et := s.q.EmploymentType
	row, err := et.WithContext(ctx).Where(et.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return EmploymentTypeItem{}, shared.ErrNotFound
		}
		return EmploymentTypeItem{}, err
	}

	return toItem(row), nil
}

func (s *Service) Create(ctx context.Context, in *CreateInput) (EmploymentTypeItem, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return EmploymentTypeItem{}, err
	}

	m := &model.EmploymentType{
		ID:       id,
		Code:     strings.ToUpper(strings.TrimSpace(in.Body.Code)),
		Name:     strings.TrimSpace(in.Body.Name),
		IsActive: true,
	}

	if err := s.q.EmploymentType.WithContext(ctx).Create(m); err != nil {
		if shared.IsUniqueViolation(err) {
			return EmploymentTypeItem{}, shared.ErrDuplicate
		}
		return EmploymentTypeItem{}, err
	}

	return toItem(m), nil
}

func (s *Service) Update(ctx context.Context, in *UpdateInput) (EmploymentTypeItem, error) {
	et := s.q.EmploymentType
	updates := make([]field.AssignExpr, 0, 3)

	if in.Body.Code != nil {
		updates = append(updates, et.Code.Value(strings.ToUpper(strings.TrimSpace(*in.Body.Code))))
	}
	if in.Body.Name != nil {
		updates = append(updates, et.Name.Value(strings.TrimSpace(*in.Body.Name)))
	}
	if in.Body.IsActive != nil {
		updates = append(updates, et.IsActive.Value(*in.Body.IsActive))
	}

	if len(updates) == 0 {
		return EmploymentTypeItem{}, shared.ErrEmptyUpdate
	}

	res, err := et.WithContext(ctx).Where(et.ID.Eq(in.ID)).UpdateSimple(updates...)
	if err != nil {
		if shared.IsUniqueViolation(err) {
			return EmploymentTypeItem{}, shared.ErrDuplicate
		}
		return EmploymentTypeItem{}, err
	}
	if res.RowsAffected == 0 {
		return EmploymentTypeItem{}, shared.ErrNotFound
	}

	return s.GetByID(ctx, in.ID)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	et := s.q.EmploymentType
	res, err := et.WithContext(ctx).Where(et.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	if res.RowsAffected == 0 {
		return shared.ErrNotFound
	}
	return nil
}
