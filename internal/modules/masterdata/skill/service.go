package skill

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gen/field"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/shared"
)

var ErrInvalidSlug = errors.New("slug must contain alphanumeric characters")

type Service struct {
	q *query.Query
}

func NewService(q *query.Query) *Service {
	return &Service{q: q}
}

func (s *Service) List(ctx context.Context, in *ListInput) ([]SkillItem, shared.PaginationMeta, error) {
	sk := s.q.Skill
	do := sk.WithContext(ctx)

	switch in.Status {
	case "active":
		do = do.Where(sk.IsActive.Is(true))
	case "inactive":
		do = do.Where(sk.IsActive.Is(false))
	}

	if cat := strings.TrimSpace(in.Category); cat != "" {
		do = do.Where(sk.Category.Lower().Eq(strings.ToLower(cat)))
	}

	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		searchCond := sk.WithContext(ctx).
			Where(sk.Slug.Lower().Like(pattern)).
			Or(sk.Name.Lower().Like(pattern))
		do = do.Where(searchCond)
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page := in.NormalizePage()
	limit := in.NormalizedLimit()

	rows, err := do.
		Order(sk.Name.Asc()).
		Offset(in.Offset()).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]SkillItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (SkillItem, error) {
	sk := s.q.Skill
	row, err := sk.WithContext(ctx).Where(sk.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return SkillItem{}, shared.ErrNotFound
		}
		return SkillItem{}, err
	}

	return toItem(row), nil
}

func (s *Service) Create(ctx context.Context, in *CreateInput) (SkillItem, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return SkillItem{}, err
	}

	rawSlug := in.Body.Slug
	if strings.TrimSpace(rawSlug) == "" {
		rawSlug = in.Body.Name
	}

	slug := normalizeSlug(rawSlug)
	if slug == "" {
		return SkillItem{}, ErrInvalidSlug
	}

	m := &model.Skill{
		ID:       id,
		Slug:     slug,
		Name:     strings.TrimSpace(in.Body.Name),
		Category: normalizeOptionalString(in.Body.Category),
		IsActive: true,
	}

	if err := s.q.Skill.WithContext(ctx).Create(m); err != nil {
		if shared.IsUniqueViolation(err) {
			return SkillItem{}, shared.ErrDuplicate
		}
		return SkillItem{}, err
	}

	return toItem(m), nil
}

func (s *Service) Update(ctx context.Context, in *UpdateInput) (SkillItem, error) {
	sk := s.q.Skill
	updates := make([]field.AssignExpr, 0, 4)

	if in.Body.Name != nil {
		updates = append(updates, sk.Name.Value(strings.TrimSpace(*in.Body.Name)))
	}
	if in.Body.Slug != nil {
		slug := normalizeSlug(*in.Body.Slug)
		if slug == "" {
			return SkillItem{}, ErrInvalidSlug
		}
		updates = append(updates, sk.Slug.Value(slug))
	}
	if in.Body.Category != nil {
		if v := strings.TrimSpace(*in.Body.Category); v == "" {
			updates = append(updates, sk.Category.Null())
		} else {
			updates = append(updates, sk.Category.Value(v))
		}
	}
	if in.Body.IsActive != nil {
		updates = append(updates, sk.IsActive.Value(*in.Body.IsActive))
	}

	if len(updates) == 0 {
		return SkillItem{}, shared.ErrEmptyUpdate
	}

	res, err := sk.WithContext(ctx).Where(sk.ID.Eq(in.ID)).UpdateSimple(updates...)
	if err != nil {
		if shared.IsUniqueViolation(err) {
			return SkillItem{}, shared.ErrDuplicate
		}
		return SkillItem{}, err
	}
	if res.RowsAffected == 0 {
		return SkillItem{}, shared.ErrNotFound
	}

	return s.GetByID(ctx, in.ID)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	sk := s.q.Skill
	res, err := sk.WithContext(ctx).Where(sk.ID.Eq(id)).Delete()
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
