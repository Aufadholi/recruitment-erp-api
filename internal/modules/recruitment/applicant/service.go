package applicant

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm/clause"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
	"recruitment-erp-api/internal/storage"
)

const dateLayout = "2006-01-02"

var (
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrAccountInactive    = errors.New("akun pelamar tidak aktif")
	ErrEmailRegistered    = errors.New("email sudah terdaftar")
	ErrValidation         = errors.New("validasi data profil gagal")
)

type AuthResult struct {
	Body         AuthOutputBody
	RefreshToken string
	RefreshTTL   time.Duration
}

type Service struct {
	q            *query.Query
	tokenMgr     *auth.TokenManager
	refreshStore *auth.RefreshStore
	store        storage.Provider
}

func NewService(q *query.Query, tokenMgr *auth.TokenManager, refreshStore *auth.RefreshStore, store storage.Provider) *Service {
	return &Service{
		q:            q,
		tokenMgr:     tokenMgr,
		refreshStore: refreshStore,
		store:        store,
	}
}

func (s *Service) Register(ctx context.Context, in *RegisterInput) (AuthResult, error) {
	email := normalizeEmail(in.Body.Email)
	fullName := strings.TrimSpace(in.Body.FullName)
	phone := strings.TrimSpace(in.Body.Phone)

	a := s.q.Applicant
	existingCount, err := a.WithContext(ctx).Where(a.Email.Eq(email)).Count()
	if err != nil {
		return AuthResult{}, fmt.Errorf("check existing applicant email: %w", err)
	}
	if existingCount > 0 {
		return AuthResult{}, ErrEmailRegistered
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(in.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate applicant uuid: %w", err)
	}

	entity := &model.Applicant{
		ID:           id,
		Code:         generateApplicantCode(id),
		FullName:     fullName,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hashed),
		IsActive:     true,
	}

	if err := a.WithContext(ctx).Create(entity); err != nil {
		if shared.IsUniqueViolation(err) {
			return AuthResult{}, ErrEmailRegistered
		}
		return AuthResult{}, fmt.Errorf("create applicant: %w", err)
	}

	return s.issueNewSession(ctx, entity)
}

func (s *Service) Login(ctx context.Context, in *LoginInput) (AuthResult, error) {
	email := normalizeEmail(in.Body.Email)

	a := s.q.Applicant
	entity, err := a.WithContext(ctx).Where(a.Email.Eq(email)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, fmt.Errorf("find applicant by email: %w", err)
	}

	if !entity.IsActive {
		return AuthResult{}, ErrAccountInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(entity.PasswordHash), []byte(in.Body.Password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	return s.issueNewSession(ctx, entity)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (AuthResult, error) {
	subjectID, newRefreshToken, _, err := s.refreshStore.Rotate(ctx, auth.ActorApplicant, rawRefreshToken)
	if err != nil {
		return AuthResult{}, err
	}

	a := s.q.Applicant
	entity, err := a.WithContext(ctx).Where(a.ID.Eq(subjectID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			_ = s.refreshStore.RevokeAllForSubject(ctx, auth.ActorApplicant, subjectID)
			return AuthResult{}, auth.ErrInvalidRefreshToken
		}
		return AuthResult{}, fmt.Errorf("find applicant for refresh: %w", err)
	}

	if !entity.IsActive {
		_ = s.refreshStore.RevokeAllForSubject(ctx, auth.ActorApplicant, subjectID)
		return AuthResult{}, ErrAccountInactive
	}

	body, err := s.buildAuthBody(entity)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Body:         body,
		RefreshToken: newRefreshToken,
		RefreshTTL:   s.refreshStore.TTL(),
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	return s.refreshStore.Revoke(ctx, auth.ActorApplicant, rawRefreshToken)
}

func (s *Service) GetProfile(ctx context.Context, applicantID uuid.UUID) (ApplicantProfile, error) {
	profile, _, _, err := s.LoadProfileWithActiveFiles(ctx, s.q, applicantID)
	return profile, err
}

// LoadProfileWithActiveFiles juga dipakai oleh modul application saat membuat profile_snapshot.
func (s *Service) LoadProfileWithActiveFiles(
	ctx context.Context,
	q *query.Query,
	applicantID uuid.UUID,
) (ApplicantProfile, *model.ApplicantFile, *model.ApplicantFile, error) {
	a := q.Applicant
	entity, err := a.WithContext(ctx).Where(a.ID.Eq(applicantID)).First()
	if err != nil {
		if shared.IsNotFound(err) {
			return ApplicantProfile{}, nil, nil, shared.ErrNotFound
		}
		return ApplicantProfile{}, nil, nil, fmt.Errorf("load applicant: %w", err)
	}

	f := q.ApplicantFile
	activeFiles, err := f.WithContext(ctx).
		Where(f.ApplicantID.Eq(applicantID), f.IsActive.Is(true)).
		Find()
	if err != nil {
		return ApplicantProfile{}, nil, nil, fmt.Errorf("load active files: %w", err)
	}

	var cvModel, photoModel *model.ApplicantFile
	var cvItem, photoItem, ijazahItem *ApplicantFileItem
	for _, file := range activeFiles {
		item := toFileItem(file)
		switch storage.FileKind(file.FileKind) {
		case storage.FileKindCV:
			cvModel = file
			cvItem = &item
		case storage.FileKindFotoProfile:
			photoModel = file
			photoItem = &item
		case storage.FileKindIjazahNilai:
			ijazahItem = &item
		}
	}

	fm := q.ApplicantFamilyMember
	familyRows, err := fm.WithContext(ctx).
		Where(fm.ApplicantID.Eq(applicantID)).
		Order(fm.RelationType.Asc()).
		Find()
	if err != nil {
		return ApplicantProfile{}, nil, nil, fmt.Errorf("load family members: %w", err)
	}

	exp := q.ApplicantExperience
	expRows, err := exp.WithContext(ctx).
		Where(exp.ApplicantID.Eq(applicantID)).
		Order(exp.StartDate.Desc()).
		Find()
	if err != nil {
		return ApplicantProfile{}, nil, nil, fmt.Errorf("load experiences: %w", err)
	}

	empTypeMap, err := s.hydrateEmploymentTypes(ctx, q, expRows)
	if err != nil {
		return ApplicantProfile{}, nil, nil, err
	}

	edu := q.ApplicantEducation
	eduRows, err := edu.WithContext(ctx).
		Where(edu.ApplicantID.Eq(applicantID)).
		Order(edu.StartDate.Desc()).
		Find()
	if err != nil {
		return ApplicantProfile{}, nil, nil, fmt.Errorf("load educations: %w", err)
	}

	familyItems := make([]FamilyMemberItem, 0, len(familyRows))
	for _, row := range familyRows {
		familyItems = append(familyItems, FamilyMemberItem{
			ID:             row.ID,
			RelationType:   row.RelationType,
			FullName:       row.FullName,
			Phone:          row.Phone,
			RelationLabel:  row.RelationLabel,
			EducationLevel: row.EducationLevel,
			Occupation:     row.Occupation,
			Age:            row.Age,
		})
	}

	expItems := make([]ExperienceItem, 0, len(expRows))
	for _, row := range expRows {
		expItems = append(expItems, ExperienceItem{
			ID:             row.ID,
			CompanyName:    row.CompanyName,
			JobTitle:       row.JobTitle,
			EmploymentType: empTypeMap[row.EmploymentTypeID],
			ProvinceCode:   row.ProvinceCode,
			ProvinceName:   row.ProvinceName,
			CityName:       row.CityName,
			Country:        row.Country,
			StartDate:      row.StartDate.Format(dateLayout),
			EndDate:        formatDatePtr(row.EndDate),
			IsCurrent:      row.IsCurrent,
			Description:    row.Description,
		})
	}

	eduItems := make([]EducationItem, 0, len(eduRows))
	for _, row := range eduRows {
		eduItems = append(eduItems, EducationItem{
			ID:              row.ID,
			InstitutionName: row.InstitutionName,
			EducationLevel:  row.EducationLevel,
			Major:           row.Major,
			StartDate:       row.StartDate.Format(dateLayout),
			EndDate:         formatDatePtr(row.EndDate),
			IsCurrent:       row.IsCurrent,
			Description:     row.Description,
		})
	}

	return ApplicantProfile{
		ID:                 entity.ID,
		Code:               entity.Code,
		FullName:           entity.FullName,
		Email:              entity.Email,
		Phone:              entity.Phone,
		IsProfileCompleted: entity.ProfileCompletedAt != nil,
		ProfileCompletedAt: entity.ProfileCompletedAt,
		CV:                 cvItem,
		Photo:              photoItem,
		IjazahNilai:        ijazahItem,
		FamilyMembers:      familyItems,
		Experiences:        expItems,
		Educations:         eduItems,
	}, cvModel, photoModel, nil
}

func (s *Service) UpdateProfile(ctx context.Context, applicantID uuid.UUID, in *UpdateProfileInput) (ApplicantProfile, error) {
	fullName := strings.TrimSpace(in.Body.FullName)
	phone := strings.TrimSpace(in.Body.Phone)
	if fullName == "" || phone == "" {
		return ApplicantProfile{}, fmt.Errorf("%w: nama lengkap dan nomor telepon wajib diisi", ErrValidation)
	}

	if len(in.Body.Experiences) > MaxExperiences {
		return ApplicantProfile{}, fmt.Errorf("%w: maksimal %d pengalaman kerja", ErrValidation, MaxExperiences)
	}

	familyModels, err := buildFamilyModels(applicantID, in.Body.FamilyMembers)
	if err != nil {
		return ApplicantProfile{}, err
	}

	expModels, empTypeIDs, err := buildExperienceModels(applicantID, in.Body.Experiences)
	if err != nil {
		return ApplicantProfile{}, err
	}

	eduModels, err := buildEducationModels(applicantID, in.Body.Educations)
	if err != nil {
		return ApplicantProfile{}, err
	}

	err = s.q.Transaction(func(tx *query.Query) error {
		// Lock baris pelamar untuk mencegah race condition update bersamaan & memastikan aturan maks. 5 pengalaman
		a := tx.Applicant
		if _, err := a.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(a.ID.Eq(applicantID)).
			First(); err != nil {
			if shared.IsNotFound(err) {
				return shared.ErrNotFound
			}
			return fmt.Errorf("lock applicant: %w", err)
		}

		// Validasi semua employment_type_id yang dipakai pengalaman benar-benar ada dan aktif
		if len(empTypeIDs) > 0 {
			et := tx.EmploymentType
			activeCount, err := et.WithContext(ctx).
				Where(et.ID.In(shared.ToUUIDValuers(empTypeIDs)...), et.IsActive.Is(true)).
				Count()
			if err != nil {
				return fmt.Errorf("validate employment types: %w", err)
			}
			if int(activeCount) != len(empTypeIDs) {
				return fmt.Errorf("%w: terdapat employment_type_id yang tidak valid atau tidak aktif", ErrValidation)
			}
		}

		if _, err := a.WithContext(ctx).
			Where(a.ID.Eq(applicantID)).
			UpdateSimple(
				a.FullName.Value(fullName),
				a.Phone.Value(phone),
			); err != nil {
			return fmt.Errorf("update applicant identity: %w", err)
		}

		// Replace family members
		fm := tx.ApplicantFamilyMember
		if _, err := fm.WithContext(ctx).Where(fm.ApplicantID.Eq(applicantID)).Delete(); err != nil {
			return fmt.Errorf("clear family members: %w", err)
		}
		if len(familyModels) > 0 {
			if err := fm.WithContext(ctx).CreateInBatches(familyModels, 10); err != nil {
				return fmt.Errorf("insert family members: %w", err)
			}
		}

		// Replace experiences
		exp := tx.ApplicantExperience
		if _, err := exp.WithContext(ctx).Where(exp.ApplicantID.Eq(applicantID)).Delete(); err != nil {
			return fmt.Errorf("clear experiences: %w", err)
		}
		if len(expModels) > 0 {
			if err := exp.WithContext(ctx).CreateInBatches(expModels, 10); err != nil {
				return fmt.Errorf("insert experiences: %w", err)
			}
		}

		// Replace educations
		edu := tx.ApplicantEducation
		if _, err := edu.WithContext(ctx).Where(edu.ApplicantID.Eq(applicantID)).Delete(); err != nil {
			return fmt.Errorf("clear educations: %w", err)
		}
		if len(eduModels) > 0 {
			if err := edu.WithContext(ctx).CreateInBatches(eduModels, 10); err != nil {
				return fmt.Errorf("insert educations: %w", err)
			}
		}

		return s.refreshProfileCompletionTx(ctx, tx, applicantID)
	})
	if err != nil {
		return ApplicantProfile{}, err
	}

	return s.GetProfile(ctx, applicantID)
}

func (s *Service) UploadFile(
	ctx context.Context,
	applicantID uuid.UUID,
	kind storage.FileKind,
	originalName string,
	r io.Reader,
) (ApplicantFileItem, error) {
	validated, err := storage.ReadAndValidate(r, kind)
	if err != nil {
		return ApplicantFileItem{}, err
	}

	fileID, err := uuid.NewV7()
	if err != nil {
		return ApplicantFileItem{}, fmt.Errorf("generate file uuid: %w", err)
	}

	var folder string
	switch kind {
	case storage.FileKindCV:
		folder = "cv"
	case storage.FileKindFotoProfile:
		folder = "foto_profile"
	case storage.FileKindIjazahNilai:
		folder = "ijazah_nilai"
	default:
		return ApplicantFileItem{}, fmt.Errorf("%w: jenis file tidak dikenali", storage.ErrUnsupportedFileType)
	}
	objectPath := fmt.Sprintf("%s/%s/%s%s", folder, applicantID.String(), fileID.String(), validated.Extension)

	if err := s.store.Upload(ctx, objectPath, validated.MimeType, validated.Data); err != nil {
		return ApplicantFileItem{}, fmt.Errorf("upload file to storage: %w", err)
	}

	newEntity := &model.ApplicantFile{
		ID:           fileID,
		ApplicantID:  applicantID,
		FileKind:     string(kind),
		OriginalName: sanitizeFileName(originalName, string(kind)+validated.Extension),
		StorageKey:   objectPath,
		MimeType:     validated.MimeType,
		SizeBytes:    validated.SizeBytes,
		IsActive:     true,
	}

	var obsoleteStorageKey string

	txErr := s.q.Transaction(func(tx *query.Query) error {
		a := tx.Applicant
		if _, err := a.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(a.ID.Eq(applicantID)).
			First(); err != nil {
			if shared.IsNotFound(err) {
				return shared.ErrNotFound
			}
			return fmt.Errorf("lock applicant: %w", err)
		}

		f := tx.ApplicantFile
		oldFile, err := f.WithContext(ctx).
			Where(
				f.ApplicantID.Eq(applicantID),
				f.FileKind.Eq(string(kind)),
				f.IsActive.Is(true),
			).
			First()
		if err != nil && !shared.IsNotFound(err) {
			return fmt.Errorf("find existing active file: %w", err)
		}

		if oldFile != nil {
			if _, err := f.WithContext(ctx).
				Where(f.ID.Eq(oldFile.ID)).
				Update(f.IsActive, false); err != nil {
				return fmt.Errorf("deactivate old file: %w", err)
			}

			app := tx.Application
			refCount, err := app.WithContext(ctx).
				Where(app.CvFileID.Eq(oldFile.ID)).
				Or(app.PhotoFileID.Eq(oldFile.ID)).
				Count()
			if err != nil {
				return fmt.Errorf("check old file references: %w", err)
			}
			if refCount == 0 {
				if _, err := f.WithContext(ctx).Where(f.ID.Eq(oldFile.ID)).Delete(); err != nil {
					return fmt.Errorf("soft delete unused old file: %w", err)
				}
				obsoleteStorageKey = oldFile.StorageKey
			}
		}

		if err := f.WithContext(ctx).Create(newEntity); err != nil {
			return fmt.Errorf("insert applicant file: %w", err)
		}

		return s.refreshProfileCompletionTx(ctx, tx, applicantID)
	})

	if txErr != nil {
		// Bersihkan file yatim bila transaksi DB gagal
		_ = s.store.Delete(ctx, objectPath)
		return ApplicantFileItem{}, txErr
	}

	if obsoleteStorageKey != "" {
		_ = s.store.Delete(ctx, obsoleteStorageKey)
	}

	return toFileItem(newEntity), nil
}

func (s *Service) DownloadOwnFile(ctx context.Context, applicantID, fileID uuid.UUID) (*model.ApplicantFile, []byte, error) {
	f := s.q.ApplicantFile
	file, err := f.WithContext(ctx).
		Where(f.ID.Eq(fileID), f.ApplicantID.Eq(applicantID)).
		First()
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
		return nil, nil, fmt.Errorf("read stored file: %w", err)
	}

	return file, data, nil
}

func (s *Service) ListActiveEmploymentTypes(ctx context.Context) ([]EmploymentTypeRef, error) {
	et := s.q.EmploymentType
	rows, err := et.WithContext(ctx).
		Where(et.IsActive.Is(true)).
		Order(et.Name.Asc()).
		Find()
	if err != nil {
		return nil, fmt.Errorf("list active employment types: %w", err)
	}

	items := make([]EmploymentTypeRef, 0, len(rows))
	for _, row := range rows {
		items = append(items, EmploymentTypeRef{
			ID:   row.ID,
			Code: row.Code,
			Name: row.Name,
		})
	}
	return items, nil
}

// --- Helpers ---

func (s *Service) issueNewSession(ctx context.Context, entity *model.Applicant) (AuthResult, error) {
	body, err := s.buildAuthBody(entity)
	if err != nil {
		return AuthResult{}, err
	}

	refreshToken, _, err := s.refreshStore.Issue(ctx, auth.ActorApplicant, entity.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Body:         body,
		RefreshToken: refreshToken,
		RefreshTTL:   s.refreshStore.TTL(),
	}, nil
}

func (s *Service) buildAuthBody(entity *model.Applicant) (AuthOutputBody, error) {
	token, expiresAt, err := s.tokenMgr.GenerateApplicant(entity.ID)
	if err != nil {
		return AuthOutputBody{}, fmt.Errorf("generate applicant token: %w", err)
	}

	return AuthOutputBody{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		Applicant: ApplicantSummary{
			ID:                 entity.ID,
			Code:               entity.Code,
			FullName:           entity.FullName,
			Email:              entity.Email,
			Phone:              entity.Phone,
			IsProfileCompleted: entity.ProfileCompletedAt != nil,
			ProfileCompletedAt: entity.ProfileCompletedAt,
		},
	}, nil
}

func (s *Service) refreshProfileCompletionTx(ctx context.Context, tx *query.Query, applicantID uuid.UUID) error {
	a := tx.Applicant
	entity, err := a.WithContext(ctx).Where(a.ID.Eq(applicantID)).First()
	if err != nil {
		return fmt.Errorf("reload applicant for completion check: %w", err)
	}

	// Syarat profil lengkap: identitas terisi, CV aktif ada, Ayah & Ibu terisi, minimal 1 pendidikan
	hasIdentity := strings.TrimSpace(entity.FullName) != "" && strings.TrimSpace(entity.Phone) != ""

	f := tx.ApplicantFile
	cvCount, err := f.WithContext(ctx).
		Where(f.ApplicantID.Eq(applicantID), f.FileKind.Eq(string(storage.FileKindCV)), f.IsActive.Is(true)).
		Count()
	if err != nil {
		return fmt.Errorf("count active cv: %w", err)
	}

	fm := tx.ApplicantFamilyMember
	parentsCount, err := fm.WithContext(ctx).
		Where(fm.ApplicantID.Eq(applicantID), fm.RelationType.In("FATHER", "MOTHER")).
		Count()
	if err != nil {
		return fmt.Errorf("count parents: %w", err)
	}

	edu := tx.ApplicantEducation
	eduCount, err := edu.WithContext(ctx).
		Where(edu.ApplicantID.Eq(applicantID)).
		Count()
	if err != nil {
		return fmt.Errorf("count educations: %w", err)
	}

	isComplete := hasIdentity && cvCount > 0 && parentsCount >= 2 && eduCount > 0

	if isComplete && entity.ProfileCompletedAt == nil {
		now := time.Now()
		if _, err := a.WithContext(ctx).
			Where(a.ID.Eq(applicantID)).
			UpdateSimple(a.ProfileCompletedAt.Value(now)); err != nil {
			return fmt.Errorf("set profile_completed_at: %w", err)
		}
	} else if !isComplete && entity.ProfileCompletedAt != nil {
		if _, err := a.WithContext(ctx).
			Where(a.ID.Eq(applicantID)).
			UpdateSimple(a.ProfileCompletedAt.Null()); err != nil {
			return fmt.Errorf("clear profile_completed_at: %w", err)
		}
	}

	return nil
}

func (s *Service) hydrateEmploymentTypes(
	ctx context.Context,
	q *query.Query,
	exps []*model.ApplicantExperience,
) (map[uuid.UUID]EmploymentTypeRef, error) {
	result := make(map[uuid.UUID]EmploymentTypeRef)
	if len(exps) == 0 {
		return result, nil
	}

	seen := make(map[uuid.UUID]struct{}, len(exps))
	ids := make([]uuid.UUID, 0, len(exps))
	for _, e := range exps {
		if _, ok := seen[e.EmploymentTypeID]; !ok {
			seen[e.EmploymentTypeID] = struct{}{}
			ids = append(ids, e.EmploymentTypeID)
		}
	}

	et := q.EmploymentType
	rows, err := et.WithContext(ctx).Where(et.ID.In(shared.ToUUIDValuers(ids)...)).Find()
	if err != nil {
		return nil, fmt.Errorf("hydrate employment types: %w", err)
	}
	for _, row := range rows {
		result[row.ID] = EmploymentTypeRef{
			ID:   row.ID,
			Code: row.Code,
			Name: row.Name,
		}
	}
	return result, nil
}

func buildFamilyModels(applicantID uuid.UUID, inputs []FamilyMemberInput) ([]*model.ApplicantFamilyMember, error) {
	seen := make(map[string]struct{}, len(inputs))
	models := make([]*model.ApplicantFamilyMember, 0, len(inputs))

	for _, item := range inputs {
		rel := strings.ToUpper(strings.TrimSpace(item.RelationType))
		if rel != "FATHER" && rel != "MOTHER" && rel != "EMERGENCY" {
			return nil, fmt.Errorf("%w: relation_type harus FATHER, MOTHER, atau EMERGENCY", ErrValidation)
		}
		if _, dup := seen[rel]; dup {
			return nil, fmt.Errorf("%w: relation_type %s duplikat", ErrValidation, rel)
		}
		seen[rel] = struct{}{}

		id, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("generate family uuid: %w", err)
		}

		models = append(models, &model.ApplicantFamilyMember{
			ID:             id,
			ApplicantID:    applicantID,
			RelationType:   rel,
			FullName:       trimPtr(item.FullName),
			Phone:          trimPtr(item.Phone),
			RelationLabel:  trimPtr(item.RelationLabel),
			EducationLevel: trimPtr(item.EducationLevel),
			Occupation:     trimPtr(item.Occupation),
			Age:            item.Age,
		})
	}

	return models, nil
}

func buildExperienceModels(applicantID uuid.UUID, inputs []ExperienceInput) ([]*model.ApplicantExperience, []uuid.UUID, error) {
	models := make([]*model.ApplicantExperience, 0, len(inputs))
	seenEmpTypes := make(map[uuid.UUID]struct{})
	empTypeIDs := make([]uuid.UUID, 0)

	for i, item := range inputs {
		startDate, err := time.Parse(dateLayout, item.StartDate)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: start_date pengalaman ke-%d tidak valid", ErrValidation, i+1)
		}

		var endDate *time.Time
		if !item.IsCurrent && item.EndDate != nil && strings.TrimSpace(*item.EndDate) != "" {
			parsed, err := time.Parse(dateLayout, strings.TrimSpace(*item.EndDate))
			if err != nil {
				return nil, nil, fmt.Errorf("%w: end_date pengalaman ke-%d tidak valid", ErrValidation, i+1)
			}
			if parsed.Before(startDate) {
				return nil, nil, fmt.Errorf("%w: end_date pengalaman ke-%d tidak boleh sebelum start_date", ErrValidation, i+1)
			}
			endDate = &parsed
		}

		id, err := uuid.NewV7()
		if err != nil {
			return nil, nil, fmt.Errorf("generate experience uuid: %w", err)
		}

		country := strings.TrimSpace(item.Country)
		if country == "" {
			country = "Indonesia"
		}

		if _, ok := seenEmpTypes[item.EmploymentTypeID]; !ok {
			seenEmpTypes[item.EmploymentTypeID] = struct{}{}
			empTypeIDs = append(empTypeIDs, item.EmploymentTypeID)
		}

		models = append(models, &model.ApplicantExperience{
			ID:               id,
			ApplicantID:      applicantID,
			CompanyName:      strings.TrimSpace(item.CompanyName),
			JobTitle:         strings.TrimSpace(item.JobTitle),
			EmploymentTypeID: item.EmploymentTypeID,
			ProvinceCode:     trimPtr(item.ProvinceCode),
			ProvinceName:     trimPtr(item.ProvinceName),
			CityName:         strings.TrimSpace(item.CityName),
			Country:          country,
			StartDate:        startDate,
			EndDate:          endDate,
			IsCurrent:        item.IsCurrent,
			Description:      trimPtr(item.Description),
		})
	}

	return models, empTypeIDs, nil
}

func buildEducationModels(applicantID uuid.UUID, inputs []EducationInput) ([]*model.ApplicantEducation, error) {
	models := make([]*model.ApplicantEducation, 0, len(inputs))

	for i, item := range inputs {
		startDate, err := time.Parse(dateLayout, item.StartDate)
		if err != nil {
			return nil, fmt.Errorf("%w: start_date pendidikan ke-%d tidak valid", ErrValidation, i+1)
		}

		var endDate *time.Time
		if !item.IsCurrent && item.EndDate != nil && strings.TrimSpace(*item.EndDate) != "" {
			parsed, err := time.Parse(dateLayout, strings.TrimSpace(*item.EndDate))
			if err != nil {
				return nil, fmt.Errorf("%w: end_date pendidikan ke-%d tidak valid", ErrValidation, i+1)
			}
			if parsed.Before(startDate) {
				return nil, fmt.Errorf("%w: end_date pendidikan ke-%d tidak boleh sebelum start_date", ErrValidation, i+1)
			}
			endDate = &parsed
		}

		id, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("generate education uuid: %w", err)
		}

		models = append(models, &model.ApplicantEducation{
			ID:              id,
			ApplicantID:     applicantID,
			InstitutionName: strings.TrimSpace(item.InstitutionName),
			EducationLevel:  strings.TrimSpace(item.EducationLevel),
			Major:           trimPtr(item.Major),
			StartDate:       startDate,
			EndDate:         endDate,
			IsCurrent:       item.IsCurrent,
			Description:     trimPtr(item.Description),
		})
	}

	return models, nil
}

func toFileItem(f *model.ApplicantFile) ApplicantFileItem {
	return ApplicantFileItem{
		ID:           f.ID,
		FileKind:     f.FileKind,
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		DownloadPath: "/api/v1/portal/files/" + f.ID.String(),
		CreatedAt:    f.CreatedAt,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateApplicantCode(id uuid.UUID) string {
	raw := strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))
	suffix := raw[len(raw)-6:]
	return fmt.Sprintf("APL-%d-%s", time.Now().Year(), suffix)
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

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := t.Format(dateLayout)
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
