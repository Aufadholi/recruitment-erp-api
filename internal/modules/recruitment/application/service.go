package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/modules/recruitment/applicant"
	"recruitment-erp-api/internal/shared"
	"recruitment-erp-api/internal/storage"
)

var (
	ErrJobNotAvailable   = errors.New("lowongan tidak tersedia atau sudah ditutup")
	ErrAlreadyApplied    = errors.New("anda sudah melamar pada lowongan ini")
	ErrProfileIncomplete = errors.New("lengkapi profil (identitas, CV, data ayah & ibu, dan minimal 1 pendidikan) sebelum melamar")
	ErrInvalidFilter     = errors.New("parameter filter tidak valid")
)

type Service struct {
	q            *query.Query
	applicantSvc *applicant.Service
	store        storage.Provider
}

func NewService(q *query.Query, applicantSvc *applicant.Service, store storage.Provider) *Service {
	return &Service{
		q:            q,
		applicantSvc: applicantSvc,
		store:        store,
	}
}

// --- Portal Pelamar ---

func (s *Service) Submit(ctx context.Context, applicantID, jobPostingID uuid.UUID) (PortalApplicationDetail, error) {
	var createdID uuid.UUID

	err := s.q.Transaction(func(tx *query.Query) error {
		// Lock baris pelamar agar profil tidak berubah di tengah submit & cegah double submit parallel
		ap := tx.Applicant
		if _, err := ap.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(ap.ID.Eq(applicantID)).
			First(); err != nil {
			if shared.IsNotFound(err) {
				return shared.ErrNotFound
			}
			return fmt.Errorf("lock applicant: %w", err)
		}

		// Pastikan lowongan ada, berstatus PUBLISHED, dan belum kedaluwarsa
		jp := tx.JobPosting
		job, err := jp.WithContext(ctx).Where(jp.ID.Eq(jobPostingID)).First()
		if err != nil {
			if shared.IsNotFound(err) {
				return ErrJobNotAvailable
			}
			return fmt.Errorf("find job posting: %w", err)
		}
		now := time.Now()
		if job.Status != "PUBLISHED" || (job.ExpiresAt != nil && job.ExpiresAt.Before(now)) {
			return ErrJobNotAvailable
		}

		// Cegah melamar dua kali pada lowongan yang sama
		app := tx.Application
		dupCount, err := app.WithContext(ctx).
			Where(app.JobPostingID.Eq(jobPostingID), app.ApplicantID.Eq(applicantID)).
			Count()
		if err != nil {
			return fmt.Errorf("check duplicate application: %w", err)
		}
		if dupCount > 0 {
			return ErrAlreadyApplied
		}

		// Muat profil lengkap + file aktif untuk snapshot
		profile, cvModel, photoModel, err := s.applicantSvc.LoadProfileWithActiveFiles(ctx, tx, applicantID)
		if err != nil {
			return err
		}
		if !profile.IsProfileCompleted || cvModel == nil {
			return ErrProfileIncomplete
		}

		snapshotBytes, err := json.Marshal(profile)
		if err != nil {
			return fmt.Errorf("marshal profile snapshot: %w", err)
		}

		appID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate application uuid: %w", err)
		}

		var photoID *uuid.UUID
		if photoModel != nil {
			idCopy := photoModel.ID
			photoID = &idCopy
		}

		entity := &model.Application{
			ID:              appID,
			Code:            generateApplicationCode(appID),
			JobPostingID:    jobPostingID,
			ApplicantID:     applicantID,
			CvFileID:        cvModel.ID,
			PhotoFileID:     photoID,
			Status:          StatusApplied,
			StatusLast:      nil,
			ProfileSnapshot: string(snapshotBytes),
			SubmittedAt:     now,
		}
		if err := app.WithContext(ctx).Create(entity); err != nil {
			if shared.IsUniqueViolation(err) {
				return ErrAlreadyApplied
			}
			return fmt.Errorf("create application: %w", err)
		}

		logID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate status log uuid: %w", err)
		}
		actorID := applicantID
		initialNote := "Lamaran dikirim oleh pelamar"
		if err := tx.ApplicationStatusLog.WithContext(ctx).Create(&model.ApplicationStatusLog{
			ID:            logID,
			ApplicationID: appID,
			FromStatus:    nil,
			ToStatus:      StatusApplied,
			ActorType:     LogActorApplicant,
			ActorID:       &actorID,
			Note:          &initialNote,
		}); err != nil {
			return fmt.Errorf("create initial status log: %w", err)
		}

		createdID = appID
		return nil
	})
	if err != nil {
		return PortalApplicationDetail{}, err
	}

	return s.GetPortalDetail(ctx, applicantID, createdID)
}

func (s *Service) ListPortal(ctx context.Context, applicantID uuid.UUID, in *PortalListInput) ([]PortalApplicationItem, PaginationMeta, error) {
	page, limit := normalizePagination(in.Page, in.Limit, 10)
	offset := (page - 1) * limit

	app := s.q.Application
	baseQ := app.WithContext(ctx).Where(app.ApplicantID.Eq(applicantID))
	if in.Status != "" {
		baseQ = baseQ.Where(app.Status.Eq(in.Status))
	}

	total, err := baseQ.Count()
	if err != nil {
		return nil, PaginationMeta{}, fmt.Errorf("count portal applications: %w", err)
	}

	rows, err := baseQ.Order(app.SubmittedAt.Desc()).Limit(limit).Offset(offset).Find()
	if err != nil {
		return nil, PaginationMeta{}, fmt.Errorf("list portal applications: %w", err)
	}

	jobMap, err := s.hydrateJobs(ctx, rows)
	if err != nil {
		return nil, PaginationMeta{}, err
	}

	items := make([]PortalApplicationItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, PortalApplicationItem{
			ID:          row.ID,
			Code:        row.Code,
			Job:         jobMap[row.JobPostingID],
			Status:      row.Status,
			StatusLast:  row.StatusLast,
			SubmittedAt: row.SubmittedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	return items, buildMeta(page, limit, total), nil
}

func (s *Service) GetPortalDetail(ctx context.Context, applicantID, applicationID uuid.UUID) (PortalApplicationDetail, error) {
	app := s.q.Application
	row, err := app.WithContext(ctx).
		Where(app.ID.Eq(applicationID), app.ApplicantID.Eq(applicantID)).
		First()
	if err != nil {
		if shared.IsNotFound(err) {
			return PortalApplicationDetail{}, shared.ErrNotFound
		}
		return PortalApplicationDetail{}, fmt.Errorf("get portal application: %w", err)
	}

	jobMap, err := s.hydrateJobs(ctx, []*model.Application{row})
	if err != nil {
		return PortalApplicationDetail{}, err
	}

	cvRef, photoRef, err := s.hydrateFiles(ctx, row, func(fileID uuid.UUID) string {
		return "/api/v1/portal/files/" + fileID.String()
	})
	if err != nil {
		return PortalApplicationDetail{}, err
	}

	logs, err := s.loadStatusLogs(ctx, row.ID)
	if err != nil {
		return PortalApplicationDetail{}, err
	}

	snapshot := unmarshalSnapshot(row.ProfileSnapshot)

	return PortalApplicationDetail{
		ID:              row.ID,
		Code:            row.Code,
		Job:             jobMap[row.JobPostingID],
		Status:          row.Status,
		StatusLast:      row.StatusLast,
		SubmittedAt:     row.SubmittedAt,
		UpdatedAt:       row.UpdatedAt,
		CV:              cvRef,
		Photo:           photoRef,
		ProfileSnapshot: snapshot,
		StatusLogs:      logs,
	}, nil
}

func (s *Service) Withdraw(ctx context.Context, applicantID, applicationID uuid.UUID, note *string) (PortalApplicationDetail, error) {
	err := s.q.Transaction(func(tx *query.Query) error {
		app := tx.Application
		row, err := app.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(app.ID.Eq(applicationID), app.ApplicantID.Eq(applicantID)).
			First()
		if err != nil {
			if shared.IsNotFound(err) {
				return shared.ErrNotFound
			}
			return fmt.Errorf("lock application for withdraw: %w", err)
		}

		statusLast, err := ResolveApplicantWithdraw(row.Status)
		if err != nil {
			return err
		}

		if _, err := app.WithContext(ctx).
			Where(app.ID.Eq(row.ID)).
			UpdateSimple(
				app.Status.Value(StatusWithdrawn),
				app.StatusLast.Value(*statusLast),
			); err != nil {
			return fmt.Errorf("update application withdraw status: %w", err)
		}

		logID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate withdraw log uuid: %w", err)
		}
		fromStatus := row.Status
		actorID := applicantID
		if err := tx.ApplicationStatusLog.WithContext(ctx).Create(&model.ApplicationStatusLog{
			ID:            logID,
			ApplicationID: row.ID,
			FromStatus:    &fromStatus,
			ToStatus:      StatusWithdrawn,
			ActorType:     LogActorApplicant,
			ActorID:       &actorID,
			Note:          trimPtr(note),
		}); err != nil {
			return fmt.Errorf("create withdraw status log: %w", err)
		}

		return nil
	})
	if err != nil {
		return PortalApplicationDetail{}, err
	}

	return s.GetPortalDetail(ctx, applicantID, applicationID)
}

// --- Admin ERP ---

func (s *Service) ListAdmin(ctx context.Context, in *AdminListInput) ([]AdminApplicationItem, PaginationMeta, error) {
	page, limit := normalizePagination(in.Page, in.Limit, 10)
	offset := (page - 1) * limit

	app := s.q.Application
	baseQ := app.WithContext(ctx)

	if trimmedJobID := strings.TrimSpace(in.JobPostingID); trimmedJobID != "" {
		jobID, err := uuid.Parse(trimmedJobID)
		if err != nil {
			return nil, PaginationMeta{}, fmt.Errorf("%w: job_posting_id bukan UUID valid", ErrInvalidFilter)
		}
		baseQ = baseQ.Where(app.JobPostingID.Eq(jobID))
	}

	if in.Status != "" {
		baseQ = baseQ.Where(app.Status.Eq(in.Status))
	}

	if search := strings.TrimSpace(in.Search); search != "" {
		lowerPattern := "%" + strings.ToLower(search) + "%"
		codePattern := "%" + strings.ToUpper(search) + "%"

		ap := s.q.Applicant
		matchedApplicants, err := ap.WithContext(ctx).
			Select(ap.ID).
			Where(ap.FullName.Lower().Like(lowerPattern)).
			Or(ap.Email.Lower().Like(lowerPattern)).
			Or(ap.Code.Like(codePattern)).
			Find()
		if err != nil {
			return nil, PaginationMeta{}, fmt.Errorf("search applicants: %w", err)
		}

		applicantIDs := make([]uuid.UUID, 0, len(matchedApplicants))
		for _, a := range matchedApplicants {
			applicantIDs = append(applicantIDs, a.ID)
		}

		if len(applicantIDs) > 0 {
			searchCond := app.WithContext(ctx).Where(app.Code.Like(codePattern)).Or(app.ApplicantID.In(shared.ToUUIDValuers(applicantIDs)...))
			baseQ = baseQ.Where(searchCond)
			// baseQ = baseQ.Where(app.Code.Like(codePattern)).Or(app.ApplicantID.In(shared.ToUUIDValuers(applicantIDs)...))
		} else {
			baseQ = baseQ.Where(app.Code.Like(codePattern))
		}
	}

	total, err := baseQ.Count()
	if err != nil {
		return nil, PaginationMeta{}, fmt.Errorf("count admin applications: %w", err)
	}

	rows, err := baseQ.Order(app.SubmittedAt.Desc()).Limit(limit).Offset(offset).Find()
	if err != nil {
		return nil, PaginationMeta{}, fmt.Errorf("list admin applications: %w", err)
	}

	jobMap, err := s.hydrateJobs(ctx, rows)
	if err != nil {
		return nil, PaginationMeta{}, err
	}
	applicantMap, err := s.hydrateApplicants(ctx, rows)
	if err != nil {
		return nil, PaginationMeta{}, err
	}

	items := make([]AdminApplicationItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, AdminApplicationItem{
			ID:          row.ID,
			Code:        row.Code,
			Job:         jobMap[row.JobPostingID],
			Applicant:   applicantMap[row.ApplicantID],
			Status:      row.Status,
			StatusLast:  row.StatusLast,
			SubmittedAt: row.SubmittedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	return items, buildMeta(page, limit, total), nil
}

func (s *Service) GetAdminDetail(ctx context.Context, applicationID uuid.UUID) (AdminApplicationDetail, error) {
	app := s.q.Application
	row, err := app.WithContext(ctx).Where(app.ID.Eq(applicationID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return AdminApplicationDetail{}, shared.ErrNotFound
		}
		return AdminApplicationDetail{}, fmt.Errorf("get admin application: %w", err)
	}

	jobMap, err := s.hydrateJobs(ctx, []*model.Application{row})
	if err != nil {
		return AdminApplicationDetail{}, err
	}
	applicantMap, err := s.hydrateApplicants(ctx, []*model.Application{row})
	if err != nil {
		return AdminApplicationDetail{}, err
	}

	cvRef, photoRef, err := s.hydrateFiles(ctx, row, func(fileID uuid.UUID) string {
		return fmt.Sprintf("/api/v1/admin/applications/%s/files/%s", row.ID.String(), fileID.String())
	})
	if err != nil {
		return AdminApplicationDetail{}, err
	}

	logs, err := s.loadStatusLogs(ctx, row.ID)
	if err != nil {
		return AdminApplicationDetail{}, err
	}

	return AdminApplicationDetail{
		ID:              row.ID,
		Code:            row.Code,
		Job:             jobMap[row.JobPostingID],
		Applicant:       applicantMap[row.ApplicantID],
		Status:          row.Status,
		StatusLast:      row.StatusLast,
		SubmittedAt:     row.SubmittedAt,
		UpdatedAt:       row.UpdatedAt,
		CV:              cvRef,
		Photo:           photoRef,
		ProfileSnapshot: unmarshalSnapshot(row.ProfileSnapshot),
		StatusLogs:      logs,
	}, nil
}

func (s *Service) UpdateStatusAdmin(
	ctx context.Context,
	adminUserID uuid.UUID,
	applicationID uuid.UUID,
	targetStatus string,
	note *string,
) (AdminApplicationDetail, error) {
	err := s.q.Transaction(func(tx *query.Query) error {
		app := tx.Application
		row, err := app.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(app.ID.Eq(applicationID)).
			First()
		if err != nil {
			if shared.IsNotFound(err) {
				return shared.ErrNotFound
			}
			return fmt.Errorf("lock application for status update: %w", err)
		}

		statusLast, err := ResolveAdminTransition(row.Status, targetStatus)
		if err != nil {
			return err
		}

		if statusLast != nil {
			if _, err := app.WithContext(ctx).
				Where(app.ID.Eq(row.ID)).
				UpdateSimple(
					app.Status.Value(targetStatus),
					app.StatusLast.Value(*statusLast),
				); err != nil {
				return fmt.Errorf("update application rejected status: %w", err)
			}
		} else {
			if _, err := app.WithContext(ctx).
				Where(app.ID.Eq(row.ID)).
				UpdateSimple(
					app.Status.Value(targetStatus),
					app.StatusLast.Null(),
				); err != nil {
				return fmt.Errorf("update application progress status: %w", err)
			}
		}

		logID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate admin status log uuid: %w", err)
		}
		fromStatus := row.Status
		actorID := adminUserID
		if err := tx.ApplicationStatusLog.WithContext(ctx).Create(&model.ApplicationStatusLog{
			ID:            logID,
			ApplicationID: row.ID,
			FromStatus:    &fromStatus,
			ToStatus:      targetStatus,
			ActorType:     LogActorAdmin,
			ActorID:       &actorID,
			Note:          trimPtr(note),
		}); err != nil {
			return fmt.Errorf("create admin status log: %w", err)
		}

		return nil
	})
	if err != nil {
		return AdminApplicationDetail{}, err
	}

	return s.GetAdminDetail(ctx, applicationID)
}

func (s *Service) DownloadApplicationFileAdmin(ctx context.Context, applicationID, fileID uuid.UUID) (*model.ApplicantFile, []byte, error) {
	app := s.q.Application
	row, err := app.WithContext(ctx).Where(app.ID.Eq(applicationID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return nil, nil, shared.ErrNotFound
		}
		return nil, nil, fmt.Errorf("find application for file download: %w", err)
	}

	belongsToApp := row.CvFileID == fileID || (row.PhotoFileID != nil && *row.PhotoFileID == fileID)
	if !belongsToApp {
		return nil, nil, shared.ErrNotFound
	}

	f := s.q.ApplicantFile
	file, err := f.WithContext(ctx).Where(f.ID.Eq(fileID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return nil, nil, shared.ErrNotFound
		}
		return nil, nil, fmt.Errorf("find applicant file: %w", err)
	}

	data, err := s.store.Read(ctx, file.StorageKey)
	if err != nil {
		if errors.Is(err, storage.ErrFileNotFound) {
			return nil, nil, shared.ErrNotFound
		}
		return nil, nil, fmt.Errorf("read stored application file: %w", err)
	}

	return file, data, nil
}

// --- Hydration & Helpers ---

func (s *Service) hydrateJobs(ctx context.Context, rows []*model.Application) (map[uuid.UUID]JobRef, error) {
	result := make(map[uuid.UUID]JobRef, len(rows))
	if len(rows) == 0 {
		return result, nil
	}

	seen := make(map[uuid.UUID]struct{}, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		if _, ok := seen[r.JobPostingID]; !ok {
			seen[r.JobPostingID] = struct{}{}
			ids = append(ids, r.JobPostingID)
		}
	}

	jp := s.q.JobPosting
	jobs, err := jp.WithContext(ctx).Unscoped().Where(jp.ID.In(shared.ToUUIDValuers(ids)...)).Find()
	if err != nil {
		return nil, fmt.Errorf("hydrate job postings: %w", err)
	}
	for _, j := range jobs {
		result[j.ID] = JobRef{
			ID:       j.ID,
			Code:     j.Code,
			Slug:     j.Slug,
			Title:    j.Title,
			WorkMode: j.WorkMode,
			Status:   j.Status,
		}
	}
	return result, nil
}

func (s *Service) hydrateApplicants(ctx context.Context, rows []*model.Application) (map[uuid.UUID]ApplicantBrief, error) {
	result := make(map[uuid.UUID]ApplicantBrief, len(rows))
	if len(rows) == 0 {
		return result, nil
	}

	seen := make(map[uuid.UUID]struct{}, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		if _, ok := seen[r.ApplicantID]; !ok {
			seen[r.ApplicantID] = struct{}{}
			ids = append(ids, r.ApplicantID)
		}
	}

	ap := s.q.Applicant
	applicants, err := ap.WithContext(ctx).Unscoped().Where(ap.ID.In(shared.ToUUIDValuers(ids)...)).Find()
	if err != nil {
		return nil, fmt.Errorf("hydrate applicants: %w", err)
	}
	for _, a := range applicants {
		result[a.ID] = ApplicantBrief{
			ID:       a.ID,
			Code:     a.Code,
			FullName: a.FullName,
			Email:    a.Email,
			Phone:    a.Phone,
		}
	}
	return result, nil
}

func (s *Service) hydrateFiles(
	ctx context.Context,
	row *model.Application,
	buildPath func(fileID uuid.UUID) string,
) (*ApplicationFileRef, *ApplicationFileRef, error) {
	ids := []uuid.UUID{row.CvFileID}
	if row.PhotoFileID != nil {
		ids = append(ids, *row.PhotoFileID)
	}

	f := s.q.ApplicantFile
	files, err := f.WithContext(ctx).Unscoped().Where(f.ID.In(shared.ToUUIDValuers(ids)...)).Find()
	if err != nil {
		return nil, nil, fmt.Errorf("hydrate application files: %w", err)
	}

	var cvRef, photoRef *ApplicationFileRef
	for _, file := range files {
		ref := &ApplicationFileRef{
			ID:           file.ID,
			FileKind:     file.FileKind,
			OriginalName: file.OriginalName,
			MimeType:     file.MimeType,
			SizeBytes:    file.SizeBytes,
			DownloadPath: buildPath(file.ID),
		}
		if file.ID == row.CvFileID {
			cvRef = ref
		} else if row.PhotoFileID != nil && file.ID == *row.PhotoFileID {
			photoRef = ref
		}
	}

	return cvRef, photoRef, nil
}

func (s *Service) loadStatusLogs(ctx context.Context, applicationID uuid.UUID) ([]StatusLogItem, error) {
	l := s.q.ApplicationStatusLog
	rows, err := l.WithContext(ctx).
		Where(l.ApplicationID.Eq(applicationID)).
		Order(l.CreatedAt.Asc()).
		Find()
	if err != nil {
		return nil, fmt.Errorf("load application status logs: %w", err)
	}

	items := make([]StatusLogItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, StatusLogItem{
			ID:         r.ID,
			FromStatus: r.FromStatus,
			ToStatus:   r.ToStatus,
			ActorType:  r.ActorType,
			ActorID:    r.ActorID,
			Note:       r.Note,
			CreatedAt:  r.CreatedAt,
		})
	}
	return items, nil
}

func unmarshalSnapshot(raw string) applicant.ApplicantProfile {
	var profile applicant.ApplicantProfile
	_ = json.Unmarshal([]byte(raw), &profile)
	if profile.FamilyMembers == nil {
		profile.FamilyMembers = []applicant.FamilyMemberItem{}
	}
	if profile.Experiences == nil {
		profile.Experiences = []applicant.ExperienceItem{}
	}
	if profile.Educations == nil {
		profile.Educations = []applicant.EducationItem{}
	}
	return profile
}

func generateApplicationCode(id uuid.UUID) string {
	raw := strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))
	suffix := raw[len(raw)-6:]
	return fmt.Sprintf("APP-%d-%s", time.Now().Year(), suffix)
}

func normalizePagination(page, limit, defaultLimit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultLimit
	}
	return page, limit
}

func buildMeta(page, limit int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalItems: total,
		TotalPages: totalPages,
	}
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func sanitizeFileName(name, fallback string) string {
	base := filepath.Base(strings.TrimSpace(name))
	base = strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(base)
	if base == "" || base == "." || base == "/" {
		return fallback
	}
	if len(base) > 200 {
		return base[:200]
	}
	return base
}
