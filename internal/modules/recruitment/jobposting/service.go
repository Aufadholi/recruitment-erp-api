package jobposting

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gen/field"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/shared"
)

var (
	ErrInvalidReference  = errors.New("referenced master data not found or inactive")
	ErrInvalidSalary     = errors.New("salary_max must be greater than or equal to salary_min")
	ErrInvalidFilter     = errors.New("invalid filter parameter")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type Service struct {
	q *query.Query
}

func NewService(q *query.Query) *Service {
	return &Service{q: q}
}

func (s *Service) ListAdmin(ctx context.Context, in *AdminListJobPostingsInput) ([]AdminJobPostingItem, shared.PaginationMeta, error) {
	jp := s.q.JobPosting
	do := jp.WithContext(ctx)

	if in.Status != "" {
		do = do.Where(jp.Status.Eq(in.Status))
	}
	if in.WorkMode != "" {
		do = do.Where(jp.WorkMode.Eq(in.WorkMode))
	}
	if in.DepartmentID != "" {
		deptID, err := uuid.Parse(in.DepartmentID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid department_id", ErrInvalidFilter)
		}
		do = do.Where(jp.DepartmentID.Eq(deptID))
	}
	if in.JobLocationID != "" {
		locID, err := uuid.Parse(in.JobLocationID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid job_location_id", ErrInvalidFilter)
		}
		do = do.Where(jp.JobLocationID.Eq(locID))
	}
	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		searchCond := jp.WithContext(ctx).
			Where(jp.Code.Lower().Like(pattern)).
			Or(jp.Title.Lower().Like(pattern))
		do = do.Where(searchCond)
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page, limit, offset := normalizePageLimit(in.Page, in.Limit)

	rows, err := do.
		Order(jp.CreatedAt.Desc()).
		Offset(offset).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items, err := s.hydrateAdminItems(ctx, rows)
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetAdminByID(ctx context.Context, id uuid.UUID) (AdminJobPostingDetail, error) {
	jp := s.q.JobPosting
	row, err := jp.WithContext(ctx).Where(jp.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return AdminJobPostingDetail{}, shared.ErrNotFound
		}
		return AdminJobPostingDetail{}, err
	}

	items, err := s.hydrateAdminItems(ctx, []*model.JobPosting{row})
	if err != nil {
		return AdminJobPostingDetail{}, err
	}

	return AdminJobPostingDetail{
		AdminJobPostingItem: items[0],
		Summary:             row.Summary,
		Description:         row.Description,
		Requirements:        row.Requirements,
		Benefits:            row.Benefits,
		CreatedBy:           row.CreatedBy,
		UpdatedBy:           row.UpdatedBy,
	}, nil
}

func (s *Service) Create(ctx context.Context, actorID uuid.UUID, in *CreateJobPostingInput) (AdminJobPostingDetail, error) {
	if err := validateSalaryRange(in.Body.SalaryMin, in.Body.SalaryMax); err != nil {
		return AdminJobPostingDetail{}, err
	}

	uniqueSkills := deduplicateSkills(in.Body.Skills)
	if err := s.validateReferences(ctx, in.Body.DepartmentID, in.Body.JobLocationID, in.Body.JobLevelID, in.Body.EmploymentTypeID, uniqueSkills); err != nil {
		return AdminJobPostingDetail{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return AdminJobPostingDetail{}, err
	}

	title := strings.TrimSpace(in.Body.Title)
	currency := strings.ToUpper(strings.TrimSpace(in.Body.SalaryCurrency))
	if currency == "" {
		currency = "IDR"
	}

	headcount := in.Body.Headcount
	if headcount < 1 {
		headcount = 1
	}

	workMode := in.Body.WorkMode
	if workMode == "" {
		workMode = "ONSITE"
	}

	posting := &model.JobPosting{
		ID:               id,
		Code:             strings.ToUpper(strings.TrimSpace(in.Body.Code)),
		Slug:             buildPostingSlug(title, id),
		Title:            title,
		DepartmentID:     in.Body.DepartmentID,
		JobLocationID:    in.Body.JobLocationID,
		JobLevelID:       in.Body.JobLevelID,
		EmploymentTypeID: in.Body.EmploymentTypeID,
		WorkMode:         workMode,
		Headcount:        headcount,
		SalaryMin:        in.Body.SalaryMin,
		SalaryMax:        in.Body.SalaryMax,
		SalaryCurrency:   currency,
		IsSalaryVisible:  in.Body.IsSalaryVisible,
		Summary:          normalizeOptionalText(in.Body.Summary),
		Description:      strings.TrimSpace(in.Body.Description),
		Requirements:     strings.TrimSpace(in.Body.Requirements),
		Benefits:         normalizeOptionalText(in.Body.Benefits),
		Status:           StatusDraft,
		ExpiresAt:        in.Body.ExpiresAt,
		CreatedBy:        actorID,
	}

	err = s.q.Transaction(func(tx *query.Query) error {
		if err := tx.JobPosting.WithContext(ctx).Create(posting); err != nil {
			if shared.IsUniqueViolation(err) {
				return shared.ErrDuplicate
			}
			return err
		}

		if len(uniqueSkills) > 0 {
			pivotRows := make([]*model.JobPostingSkill, 0, len(uniqueSkills))
			for _, sk := range uniqueSkills {
				pivotRows = append(pivotRows, &model.JobPostingSkill{
					JobPostingID: posting.ID,
					SkillID:      sk.SkillID,
					IsRequired:   sk.IsRequired,
				})
			}
			if err := tx.JobPostingSkill.WithContext(ctx).Create(pivotRows...); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return AdminJobPostingDetail{}, err
	}

	return s.GetAdminByID(ctx, posting.ID)
}

func (s *Service) Update(ctx context.Context, actorID uuid.UUID, in *UpdateJobPostingInput) (AdminJobPostingDetail, error) {
	jp := s.q.JobPosting
	existing, err := jp.WithContext(ctx).Where(jp.ID.Eq(in.ID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return AdminJobPostingDetail{}, shared.ErrNotFound
		}
		return AdminJobPostingDetail{}, err
	}

	effectiveMin := existing.SalaryMin
	if in.Body.SalaryMin != nil {
		effectiveMin = in.Body.SalaryMin
	}
	effectiveMax := existing.SalaryMax
	if in.Body.SalaryMax != nil {
		effectiveMax = in.Body.SalaryMax
	}
	if err := validateSalaryRange(effectiveMin, effectiveMax); err != nil {
		return AdminJobPostingDetail{}, err
	}

	if in.Body.DepartmentID != nil {
		if err := s.ensureDepartmentActive(ctx, *in.Body.DepartmentID); err != nil {
			return AdminJobPostingDetail{}, err
		}
	}
	if in.Body.JobLocationID != nil {
		if err := s.ensureLocationActive(ctx, *in.Body.JobLocationID); err != nil {
			return AdminJobPostingDetail{}, err
		}
	}
	if in.Body.JobLevelID != nil {
		if err := s.ensureLevelActive(ctx, *in.Body.JobLevelID); err != nil {
			return AdminJobPostingDetail{}, err
		}
	}
	if in.Body.EmploymentTypeID != nil {
		if err := s.ensureEmploymentTypeActive(ctx, *in.Body.EmploymentTypeID); err != nil {
			return AdminJobPostingDetail{}, err
		}
	}

	var uniqueSkills []JobSkillInput
	if in.Body.Skills != nil {
		uniqueSkills = deduplicateSkills(*in.Body.Skills)
		if err := s.ensureSkillsActive(ctx, uniqueSkills); err != nil {
			return AdminJobPostingDetail{}, err
		}
	}

	updates := make([]field.AssignExpr, 0, 17)
	if in.Body.Code != nil {
		updates = append(updates, jp.Code.Value(strings.ToUpper(strings.TrimSpace(*in.Body.Code))))
	}
	if in.Body.Title != nil {
		title := strings.TrimSpace(*in.Body.Title)
		updates = append(updates, jp.Title.Value(title), jp.Slug.Value(buildPostingSlug(title, existing.ID)))
	}
	if in.Body.DepartmentID != nil {
		updates = append(updates, jp.DepartmentID.Value(*in.Body.DepartmentID))
	}
	if in.Body.JobLocationID != nil {
		updates = append(updates, jp.JobLocationID.Value(*in.Body.JobLocationID))
	}
	if in.Body.JobLevelID != nil {
		updates = append(updates, jp.JobLevelID.Value(*in.Body.JobLevelID))
	}
	if in.Body.EmploymentTypeID != nil {
		updates = append(updates, jp.EmploymentTypeID.Value(*in.Body.EmploymentTypeID))
	}
	if in.Body.WorkMode != nil {
		updates = append(updates, jp.WorkMode.Value(*in.Body.WorkMode))
	}
	if in.Body.Headcount != nil {
		updates = append(updates, jp.Headcount.Value(*in.Body.Headcount))
	}
	if in.Body.SalaryMin != nil {
		updates = append(updates, jp.SalaryMin.Value(*in.Body.SalaryMin))
	}
	if in.Body.SalaryMax != nil {
		updates = append(updates, jp.SalaryMax.Value(*in.Body.SalaryMax))
	}
	if in.Body.SalaryCurrency != nil {
		updates = append(updates, jp.SalaryCurrency.Value(strings.ToUpper(strings.TrimSpace(*in.Body.SalaryCurrency))))
	}
	if in.Body.IsSalaryVisible != nil {
		updates = append(updates, jp.IsSalaryVisible.Value(*in.Body.IsSalaryVisible))
	}
	if in.Body.Summary != nil {
		if v := strings.TrimSpace(*in.Body.Summary); v == "" {
			updates = append(updates, jp.Summary.Null())
		} else {
			updates = append(updates, jp.Summary.Value(v))
		}
	}
	if in.Body.Description != nil {
		updates = append(updates, jp.Description.Value(strings.TrimSpace(*in.Body.Description)))
	}
	if in.Body.Requirements != nil {
		updates = append(updates, jp.Requirements.Value(strings.TrimSpace(*in.Body.Requirements)))
	}
	if in.Body.Benefits != nil {
		if v := strings.TrimSpace(*in.Body.Benefits); v == "" {
			updates = append(updates, jp.Benefits.Null())
		} else {
			updates = append(updates, jp.Benefits.Value(v))
		}
	}
	if in.Body.ExpiresAt != nil {
		updates = append(updates, jp.ExpiresAt.Value(*in.Body.ExpiresAt))
	}

	if len(updates) == 0 && in.Body.Skills == nil {
		return AdminJobPostingDetail{}, shared.ErrEmptyUpdate
	}

	updates = append(updates, jp.UpdatedBy.Value(actorID))

	err = s.q.Transaction(func(tx *query.Query) error {
		if _, err := tx.JobPosting.WithContext(ctx).Where(jp.ID.Eq(in.ID)).UpdateSimple(updates...); err != nil {
			if shared.IsUniqueViolation(err) {
				return shared.ErrDuplicate
			}
			return err
		}

		if in.Body.Skills != nil {
			jps := tx.JobPostingSkill
			if _, err := jps.WithContext(ctx).Where(jps.JobPostingID.Eq(in.ID)).Delete(); err != nil {
				return err
			}

			if len(uniqueSkills) > 0 {
				pivotRows := make([]*model.JobPostingSkill, 0, len(uniqueSkills))
				for _, sk := range uniqueSkills {
					pivotRows = append(pivotRows, &model.JobPostingSkill{
						JobPostingID: in.ID,
						SkillID:      sk.SkillID,
						IsRequired:   sk.IsRequired,
					})
				}
				if err := jps.WithContext(ctx).Create(pivotRows...); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return AdminJobPostingDetail{}, err
	}

	return s.GetAdminByID(ctx, in.ID)
}

func (s *Service) ChangeStatus(ctx context.Context, actorID, id uuid.UUID, targetStatus string) (AdminJobPostingDetail, error) {
	jp := s.q.JobPosting
	existing, err := jp.WithContext(ctx).Where(jp.ID.Eq(id)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return AdminJobPostingDetail{}, shared.ErrNotFound
		}
		return AdminJobPostingDetail{}, err
	}

	if !CanTransition(existing.Status, targetStatus) {
		return AdminJobPostingDetail{}, fmt.Errorf("%w: cannot change status from %s to %s", ErrInvalidTransition, existing.Status, targetStatus)
	}

	now := time.Now().UTC()
	updates := []field.AssignExpr{
		jp.Status.Value(targetStatus),
		jp.UpdatedBy.Value(actorID),
	}

	switch targetStatus {
	case StatusPublished:
		updates = append(updates, jp.PublishedAt.Value(now), jp.ClosedAt.Null())
	case StatusClosed:
		updates = append(updates, jp.ClosedAt.Value(now))
	case StatusDraft:
		updates = append(updates, jp.ClosedAt.Null())
	}

	if _, err := jp.WithContext(ctx).Where(jp.ID.Eq(id)).UpdateSimple(updates...); err != nil {
		return AdminJobPostingDetail{}, err
	}

	return s.GetAdminByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	jp := s.q.JobPosting
	res, err := jp.WithContext(ctx).Where(jp.ID.Eq(id)).Delete()
	if err != nil {
		return err
	}
	if res.RowsAffected == 0 {
		return shared.ErrNotFound
	}
	return nil
}

// --- Public Portal Queries ---

func (s *Service) ListPublic(ctx context.Context, in *PublicListJobPostingsInput) ([]PublicJobPostingItem, shared.PaginationMeta, error) {
	jp := s.q.JobPosting
	now := time.Now().UTC()

	expiryCond := jp.WithContext(ctx).Where(jp.ExpiresAt.IsNull()).Or(jp.ExpiresAt.Gt(now))
	do := jp.WithContext(ctx).
		Where(jp.Status.Eq(StatusPublished)).
		Where(expiryCond)

	if in.WorkMode != "" {
		do = do.Where(jp.WorkMode.Eq(in.WorkMode))
	}
	if in.DepartmentID != "" {
		id, err := uuid.Parse(in.DepartmentID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid department_id", ErrInvalidFilter)
		}
		do = do.Where(jp.DepartmentID.Eq(id))
	}
	if in.JobLocationID != "" {
		id, err := uuid.Parse(in.JobLocationID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid job_location_id", ErrInvalidFilter)
		}
		do = do.Where(jp.JobLocationID.Eq(id))
	}
	if in.JobLevelID != "" {
		id, err := uuid.Parse(in.JobLevelID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid job_level_id", ErrInvalidFilter)
		}
		do = do.Where(jp.JobLevelID.Eq(id))
	}
	if in.EmploymentTypeID != "" {
		id, err := uuid.Parse(in.EmploymentTypeID)
		if err != nil {
			return nil, shared.PaginationMeta{}, fmt.Errorf("%w: invalid employment_type_id", ErrInvalidFilter)
		}
		do = do.Where(jp.EmploymentTypeID.Eq(id))
	}
	if keyword := strings.TrimSpace(in.Search); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		do = do.Where(jp.Title.Lower().Like(pattern))
	}

	total, err := do.Count()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	page, limit, offset := normalizePageLimit(in.Page, in.Limit)

	rows, err := do.
		Order(jp.PublishedAt.Desc(), jp.CreatedAt.Desc()).
		Offset(offset).
		Limit(limit).
		Find()
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	adminItems, err := s.hydrateAdminItems(ctx, rows)
	if err != nil {
		return nil, shared.PaginationMeta{}, err
	}

	items := make([]PublicJobPostingItem, 0, len(rows))
	for i, row := range rows {
		items = append(items, toPublicItem(row, adminItems[i]))
	}

	return items, shared.NewPaginationMeta(page, limit, total), nil
}

func (s *Service) GetPublicBySlug(ctx context.Context, slug string) (PublicJobPostingDetail, error) {
	jp := s.q.JobPosting
	now := time.Now().UTC()

	expiryCond := jp.WithContext(ctx).Where(jp.ExpiresAt.IsNull()).Or(jp.ExpiresAt.Gt(now))
	row, err := jp.WithContext(ctx).
		Where(jp.Slug.Lower().Eq(strings.ToLower(strings.TrimSpace(slug)))).
		Where(jp.Status.Eq(StatusPublished)).
		Where(expiryCond).
		First()
	if err != nil {
		if shared.IsNotFound(err) {
			return PublicJobPostingDetail{}, shared.ErrNotFound
		}
		return PublicJobPostingDetail{}, err
	}

	adminItems, err := s.hydrateAdminItems(ctx, []*model.JobPosting{row})
	if err != nil {
		return PublicJobPostingDetail{}, err
	}

	return PublicJobPostingDetail{
		PublicJobPostingItem: toPublicItem(row, adminItems[0]),
		Description:          row.Description,
		Requirements:         row.Requirements,
		Benefits:             row.Benefits,
	}, nil
}

// --- Internal Helpers ---

func toPublicItem(row *model.JobPosting, admin AdminJobPostingItem) PublicJobPostingItem {
	var salaryMin, salaryMax *int64
	if row.IsSalaryVisible {
		salaryMin = row.SalaryMin
		salaryMax = row.SalaryMax
	}

	return PublicJobPostingItem{
		ID:             admin.ID,
		Slug:           admin.Slug,
		Title:          admin.Title,
		Department:     admin.Department,
		JobLocation:    admin.JobLocation,
		JobLevel:       admin.JobLevel,
		EmploymentType: admin.EmploymentType,
		WorkMode:       admin.WorkMode,
		Headcount:      admin.Headcount,
		SalaryMin:      salaryMin,
		SalaryMax:      salaryMax,
		SalaryCurrency: admin.SalaryCurrency,
		Summary:        row.Summary,
		PublishedAt:    admin.PublishedAt,
		ExpiresAt:      admin.ExpiresAt,
		Skills:         admin.Skills,
	}
}

func (s *Service) hydrateAdminItems(ctx context.Context, rows []*model.JobPosting) ([]AdminJobPostingItem, error) {
	if len(rows) == 0 {
		return make([]AdminJobPostingItem, 0), nil
	}

	postingIDs := make([]uuid.UUID, 0, len(rows))
	deptSet := make(map[uuid.UUID]struct{}, len(rows))
	locSet := make(map[uuid.UUID]struct{}, len(rows))
	levelSet := make(map[uuid.UUID]struct{}, len(rows))
	empTypeSet := make(map[uuid.UUID]struct{}, len(rows))

	for _, r := range rows {
		postingIDs = append(postingIDs, r.ID)
		deptSet[r.DepartmentID] = struct{}{}
		locSet[r.JobLocationID] = struct{}{}
		levelSet[r.JobLevelID] = struct{}{}
		empTypeSet[r.EmploymentTypeID] = struct{}{}
	}

	d := s.q.Department
	depts, err := d.WithContext(ctx).Where(d.ID.In(mapKeys(deptSet)...)).Find()
	if err != nil {
		return nil, err
	}
	deptMap := make(map[uuid.UUID]RefItem, len(depts))
	for _, item := range depts {
		deptMap[item.ID] = RefItem{ID: item.ID, Code: item.Code, Name: item.Name}
	}

	jl := s.q.JobLocation
	locs, err := jl.WithContext(ctx).Where(jl.ID.In(mapKeys(locSet)...)).Find()
	if err != nil {
		return nil, err
	}
	locMap := make(map[uuid.UUID]LocationRefItem, len(locs))
	for _, item := range locs {
		locMap[item.ID] = LocationRefItem{
			ID:       item.ID,
			Code:     item.Code,
			Name:     item.Name,
			City:     item.City,
			Province: item.Province,
			Country:  item.Country,
		}
	}

	lvl := s.q.JobLevel
	levels, err := lvl.WithContext(ctx).Where(lvl.ID.In(mapKeys(levelSet)...)).Find()
	if err != nil {
		return nil, err
	}
	levelMap := make(map[uuid.UUID]RefItem, len(levels))
	for _, item := range levels {
		levelMap[item.ID] = RefItem{ID: item.ID, Code: item.Code, Name: item.Name}
	}

	et := s.q.EmploymentType
	empTypes, err := et.WithContext(ctx).Where(et.ID.In(mapKeys(empTypeSet)...)).Find()
	if err != nil {
		return nil, err
	}
	empTypeMap := make(map[uuid.UUID]RefItem, len(empTypes))
	for _, item := range empTypes {
		empTypeMap[item.ID] = RefItem{ID: item.ID, Code: item.Code, Name: item.Name}
	}

	jps := s.q.JobPostingSkill
	pivots, err := jps.WithContext(ctx).Where(jps.JobPostingID.In(toValuers(postingIDs)...)).Find()
	if err != nil {
		return nil, err
	}

	skillsByPosting := make(map[uuid.UUID][]JobSkillItem, len(rows))
	if len(pivots) > 0 {
		skillSet := make(map[uuid.UUID]struct{}, len(pivots))
		for _, p := range pivots {
			skillSet[p.SkillID] = struct{}{}
		}

		sk := s.q.Skill
		skillRows, err := sk.WithContext(ctx).Where(sk.ID.In(mapKeys(skillSet)...)).Find()
		if err != nil {
			return nil, err
		}
		skillMap := make(map[uuid.UUID]*model.Skill, len(skillRows))
		for _, item := range skillRows {
			skillMap[item.ID] = item
		}

		for _, p := range pivots {
			sm, ok := skillMap[p.SkillID]
			if !ok {
				continue
			}
			skillsByPosting[p.JobPostingID] = append(skillsByPosting[p.JobPostingID], JobSkillItem{
				ID:         sm.ID,
				Slug:       sm.Slug,
				Name:       sm.Name,
				Category:   sm.Category,
				IsRequired: p.IsRequired,
			})
		}
	}

	result := make([]AdminJobPostingItem, 0, len(rows))
	for _, r := range rows {
		skills := skillsByPosting[r.ID]
		if skills == nil {
			skills = make([]JobSkillItem, 0)
		}

		result = append(result, AdminJobPostingItem{
			ID:              r.ID,
			Code:            r.Code,
			Slug:            r.Slug,
			Title:           r.Title,
			Department:      deptMap[r.DepartmentID],
			JobLocation:     locMap[r.JobLocationID],
			JobLevel:        levelMap[r.JobLevelID],
			EmploymentType:  empTypeMap[r.EmploymentTypeID],
			WorkMode:        r.WorkMode,
			Headcount:       r.Headcount,
			SalaryMin:       r.SalaryMin,
			SalaryMax:       r.SalaryMax,
			SalaryCurrency:  r.SalaryCurrency,
			IsSalaryVisible: r.IsSalaryVisible,
			Status:          r.Status,
			PublishedAt:     r.PublishedAt,
			ClosedAt:        r.ClosedAt,
			ExpiresAt:       r.ExpiresAt,
			Skills:          skills,
			CreatedAt:       r.CreatedAt,
			UpdatedAt:       r.UpdatedAt,
		})
	}

	return result, nil
}

func (s *Service) validateReferences(ctx context.Context, deptID, locID, levelID, empTypeID uuid.UUID, skills []JobSkillInput) error {
	if err := s.ensureDepartmentActive(ctx, deptID); err != nil {
		return err
	}
	if err := s.ensureLocationActive(ctx, locID); err != nil {
		return err
	}
	if err := s.ensureLevelActive(ctx, levelID); err != nil {
		return err
	}
	if err := s.ensureEmploymentTypeActive(ctx, empTypeID); err != nil {
		return err
	}
	return s.ensureSkillsActive(ctx, skills)
}

func (s *Service) ensureDepartmentActive(ctx context.Context, id uuid.UUID) error {
	d := s.q.Department
	count, err := d.WithContext(ctx).Where(d.ID.Eq(id), d.IsActive.Is(true)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: department_id", ErrInvalidReference)
	}
	return nil
}

func (s *Service) ensureLocationActive(ctx context.Context, id uuid.UUID) error {
	jl := s.q.JobLocation
	count, err := jl.WithContext(ctx).Where(jl.ID.Eq(id), jl.IsActive.Is(true)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: job_location_id", ErrInvalidReference)
	}
	return nil
}

func (s *Service) ensureLevelActive(ctx context.Context, id uuid.UUID) error {
	lvl := s.q.JobLevel
	count, err := lvl.WithContext(ctx).Where(lvl.ID.Eq(id), lvl.IsActive.Is(true)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: job_level_id", ErrInvalidReference)
	}
	return nil
}

func (s *Service) ensureEmploymentTypeActive(ctx context.Context, id uuid.UUID) error {
	et := s.q.EmploymentType
	count, err := et.WithContext(ctx).Where(et.ID.Eq(id), et.IsActive.Is(true)).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: employment_type_id", ErrInvalidReference)
	}
	return nil
}

func (s *Service) ensureSkillsActive(ctx context.Context, skills []JobSkillInput) error {
	if len(skills) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(skills))
	for _, sk := range skills {
		ids = append(ids, sk.SkillID)
	}

	sk := s.q.Skill
	count, err := sk.WithContext(ctx).Where(sk.ID.In(toValuers(ids)...), sk.IsActive.Is(true)).Count()
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return fmt.Errorf("%w: one or more skill_ids", ErrInvalidReference)
	}
	return nil
}

func validateSalaryRange(minVal, maxVal *int64) error {
	if minVal != nil && maxVal != nil && *maxVal < *minVal {
		return ErrInvalidSalary
	}
	return nil
}

func deduplicateSkills(skills []JobSkillInput) []JobSkillInput {
	if len(skills) == 0 {
		return nil
	}

	seen := make(map[uuid.UUID]int, len(skills))
	out := make([]JobSkillInput, 0, len(skills))
	for _, sk := range skills {
		if idx, exists := seen[sk.SkillID]; exists {
			out[idx].IsRequired = sk.IsRequired
			continue
		}
		seen[sk.SkillID] = len(out)
		out = append(out, sk)
	}
	return out
}

func normalizeOptionalText(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}

func normalizePageLimit(page, limit int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	return page, limit, (page - 1) * limit
}

func mapKeys(m map[uuid.UUID]struct{}) []driver.Valuer {
	keys := make([]driver.Valuer, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func toValuers(ids []uuid.UUID) []driver.Valuer {
	vals := make([]driver.Valuer, 0, len(ids))
	for _, id := range ids {
		vals = append(vals, id)
	}
	return vals
}
