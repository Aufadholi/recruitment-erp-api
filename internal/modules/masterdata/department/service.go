package department

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gen/field"
	"gorm.io/gorm"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/shared"
)

var (
	ErrNotFound      = errors.New("department not found")
	ErrDuplicateCode = errors.New("department code already exists")
	ErrEmptyUpdate   = errors.New("no fields provided for update")
)

type Service struct {
	q *query.Query
}

func NewService(q *query.Query) *Service {
	return &Service{q: q}
}

func (s *Service) List(ctx context.Context, in *ListInput) ([]DepartmentItem, shared.PaginationMeta, error) {
	d := s.q.Department
	do := d.WithContext(ctx)

	switch in.Status {
	case "active":
		do = do.Where(d.IsActive.Is(true))
	case "inactive":
		do = do.Where(d.IsActive.Is(false))
	}

	if search := strings.TrimSpace(in.Search); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		sub := d.WithContext(ctx).Where(d.Code.Lower().Like(pattern)).Or(d.Name.Lower().Like(pattern))
		do = do.Where(sub)
	}

	offset := (in.Page - 1) * in.Limit
	rows, total, err := do.Order(d.CreatedAt.Desc()).FindByPage(offset, in.Limit)
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]DepartmentItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}

	totalPages := int(math.Ceil(float64(total) / float64(in.Limit)))
	meta := shared.PaginationMeta{Page: in.Page, Limit: in.Limit, TotalItems: total, TotalPages: int64(totalPages)}

	return items, meta, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (DepartmentItem, error) {
	d := s.q.Department
	row, err := d.WithContext(ctx).Where(d.ID.Eq(id)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return DepartmentItem{}, ErrNotFound
		}
		return DepartmentItem{}, err
	}
	return toItem(row), nil
}

func (s *Service) Create(ctx context.Context, in *CreateInput) (DepartmentItem, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DepartmentItem{}, err
	}
	row := &model.Department{
		ID:       id,
		Code:     strings.ToUpper(strings.TrimSpace(in.Body.Code)),
		Name:     strings.TrimSpace(in.Body.Name),
		IsActive: true,
	}

	if err := s.q.Department.WithContext(ctx).Create(row); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return DepartmentItem{}, ErrDuplicateCode
		}
		return DepartmentItem{}, err
	}
	return toItem(row), nil
}

func (s *Service) Update(ctx context.Context, in *UpdateInput) (DepartmentItem, error) {
	d := s.q.Department
	updates := make([]field.AssignExpr, 0, 3)

	if in.Body.Code != nil {
		updates = append(updates, d.Code.Value(strings.ToUpper(strings.TrimSpace(*in.Body.Code))))
	}
	if in.Body.Name != nil {
		updates = append(updates, d.Name.Value(strings.TrimSpace(*in.Body.Name)))
	}
	if in.Body.IsActive != nil {
		updates = append(updates, d.IsActive.Value(*in.Body.IsActive))
	}
	if len(updates) == 0 {
		return DepartmentItem{}, ErrEmptyUpdate
	}

	info, err := d.WithContext(ctx).Where(d.ID.Eq(in.ID)).UpdateSimple(updates...)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return DepartmentItem{}, ErrDuplicateCode
		}
		return DepartmentItem{}, err
	}
	if info.RowsAffected == 0 {
		return DepartmentItem{}, ErrNotFound
	}

	row, err := d.WithContext(ctx).Where(d.ID.Eq(in.ID)).First()
	if err != nil {
		return DepartmentItem{}, err
	}
	return toItem(row), nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	d := s.q.Department
	info, err := d.WithContext(ctx).Where(d.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	if info.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
