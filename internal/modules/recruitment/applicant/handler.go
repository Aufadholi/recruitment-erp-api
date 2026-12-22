package applicant

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
	"recruitment-erp-api/internal/storage"
)

const maxUploadBodyBytes = 1 << 20 // 1 MB wrapper multipart (konten file dibatasi ketat 500 KB)

func RegisterPublicRoutes(portalAuthAPI huma.API, publicAPI huma.API, svc *Service, cookieCfg auth.CookieConfig) {
	authTags := []string{"Portal - Auth"}

	huma.Register(portalAuthAPI, huma.Operation{
		OperationID:   "portal-register",
		Method:        http.MethodPost,
		Path:          "/register",
		Summary:       "Register new applicant account",
		DefaultStatus: http.StatusCreated,
		Tags:          authTags,
	}, func(ctx context.Context, in *RegisterInput) (*AuthOutput, error) {
		res, err := svc.Register(ctx, in)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &AuthOutput{
			SetCookie: cookieCfg.BuildRefreshCookie(
				auth.PortalRefreshCookieName,
				auth.PortalRefreshCookiePath,
				res.RefreshToken,
				res.RefreshTTL,
			),
			Body: res.Body,
		}, nil
	})

	huma.Register(portalAuthAPI, huma.Operation{
		OperationID: "portal-login",
		Method:      http.MethodPost,
		Path:        "/login",
		Summary:     "Login applicant account",
		Tags:        authTags,
	}, func(ctx context.Context, in *LoginInput) (*AuthOutput, error) {
		res, err := svc.Login(ctx, in)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &AuthOutput{
			SetCookie: cookieCfg.BuildRefreshCookie(
				auth.PortalRefreshCookieName,
				auth.PortalRefreshCookiePath,
				res.RefreshToken,
				res.RefreshTTL,
			),
			Body: res.Body,
		}, nil
	})

	huma.Register(portalAuthAPI, huma.Operation{
		OperationID: "portal-refresh",
		Method:      http.MethodPost,
		Path:        "/refresh",
		Summary:     "Rotate applicant refresh token cookie and issue new access token",
		Tags:        authTags,
	}, func(ctx context.Context, in *PortalRefreshInput) (*AuthOutput, error) {
		res, err := svc.Refresh(ctx, in.RefreshToken)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &AuthOutput{
			SetCookie: cookieCfg.BuildRefreshCookie(
				auth.PortalRefreshCookieName,
				auth.PortalRefreshCookiePath,
				res.RefreshToken,
				res.RefreshTTL,
			),
			Body: res.Body,
		}, nil
	})

	huma.Register(portalAuthAPI, huma.Operation{
		OperationID:   "portal-logout",
		Method:        http.MethodPost,
		Path:          "/logout",
		Summary:       "Revoke applicant refresh token and clear auth cookie",
		DefaultStatus: http.StatusNoContent,
		Tags:          authTags,
	}, func(ctx context.Context, in *PortalRefreshInput) (*PortalLogoutOutput, error) {
		if err := svc.Logout(ctx, in.RefreshToken); err != nil {
			return nil, mapApplicantError(err)
		}
		return &PortalLogoutOutput{
			SetCookie: cookieCfg.ClearRefreshCookie(auth.PortalRefreshCookieName, auth.PortalRefreshCookiePath),
		}, nil
	})

	huma.Register(publicAPI, huma.Operation{
		OperationID: "list-public-employment-types",
		Method:      http.MethodGet,
		Path:        "/employment-types",
		Summary:     "List active employment types for portal forms",
		Tags:        []string{"Public - Reference"},
	}, func(ctx context.Context, _ *struct{}) (*PublicEmploymentTypesOutput, error) {
		items, err := svc.ListActiveEmploymentTypes(ctx)
		if err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		out := &PublicEmploymentTypesOutput{}
		out.Body.Data = items
		return out, nil
	})
}

func RegisterProtectedRoutes(portalAPI huma.API, svc *Service) {
	tags := []string{"Portal - Profile"}

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-get-me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Get authenticated applicant full profile",
		Tags:        tags,
	}, func(ctx context.Context, _ *struct{}) (*ProfileOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		profile, err := svc.GetProfile(ctx, applicantID)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &ProfileOutput{Body: profile}, nil
	})

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-update-profile",
		Method:      http.MethodPut,
		Path:        "/profile",
		Summary:     "Save or update applicant profile (family, max 5 experiences, educations)",
		Tags:        tags,
	}, func(ctx context.Context, in *UpdateProfileInput) (*ProfileOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		profile, err := svc.UpdateProfile(ctx, applicantID, in)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &ProfileOutput{Body: profile}, nil
	})

	registerUploadRoute(portalAPI, svc, tags, "portal-upload-cv", "/profile/files/cv", "Upload applicant CV (PDF, max 500 KB)", storage.FileKindCV)
	registerUploadRoute(portalAPI, svc, tags, "portal-upload-photo", "/profile/files/photo", "Upload applicant profile photo (JPG/PNG/WebP, max 500 KB)", storage.FileKindFotoProfile)
	registerUploadRoute(portalAPI, svc, tags, "portal-upload-ijazah", "/profile/files/ijazah", "Upload applicant ijazah/nilai (PDF, max 500 KB)", storage.FileKindIjazahNilai)

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-download-file",
		Method:      http.MethodGet,
		Path:        "/files/{id}",
		Summary:     "Download own uploaded CV, photo, or ijazah/nilai",
		Tags:        tags,
	}, func(ctx context.Context, in *shared.IDPathInput) (*FileDownloadOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		meta, data, err := svc.DownloadOwnFile(ctx, applicantID, in.ID)
		if err != nil {
			return nil, mapApplicantError(err)
		}

		disposition := "inline"
		switch storage.FileKind(meta.FileKind) {
		case storage.FileKindCV:
			disposition = fmt.Sprintf(`inline; filename="%s"`, sanitizeFileName(meta.OriginalName, "cv.pdf"))
		case storage.FileKindIjazahNilai:
			disposition = fmt.Sprintf(`inline; filename="%s"`, sanitizeFileName(meta.OriginalName, "ijazah-nilai.pdf"))
		}

		return &FileDownloadOutput{
			ContentType:        meta.MimeType,
			ContentDisposition: disposition,
			CacheControl:       "private, max-age=300",
			Body:               data,
		}, nil
	})
}

func registerUploadRoute(
	portalAPI huma.API,
	svc *Service,
	tags []string,
	opID, path, summary string,
	kind storage.FileKind,
) {
	huma.Register(portalAPI, huma.Operation{
		OperationID:  opID,
		Method:       http.MethodPost,
		Path:         path,
		Summary:      summary,
		MaxBodyBytes: maxUploadBodyBytes,
		Tags:         tags,
	}, func(ctx context.Context, in *FileUploadInput) (*FileUploadOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		files := in.RawBody.File["file"]
		if len(files) == 0 {
			return nil, huma.Error400BadRequest("field multipart 'file' wajib disertakan")
		}

		fh := files[0]
		src, err := fh.Open()
		if err != nil {
			return nil, huma.Error400BadRequest("gagal membuka file upload")
		}
		defer func() { _ = src.Close() }()

		item, err := svc.UploadFile(ctx, applicantID, kind, fh.Filename, src)
		if err != nil {
			return nil, mapApplicantError(err)
		}
		return &FileUploadOutput{Body: item}, nil
	})
}

func mapApplicantError(err error) error {
	switch {
	case errors.Is(err, ErrEmailRegistered):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, ErrInvalidCredentials),
		errors.Is(err, auth.ErrInvalidRefreshToken),
		errors.Is(err, auth.ErrRefreshTokenReused):
		return huma.Error401Unauthorized(err.Error())
	case errors.Is(err, ErrAccountInactive):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, ErrValidation),
		errors.Is(err, storage.ErrFileEmpty),
		errors.Is(err, storage.ErrUnsupportedFileType):
		return huma.Error400BadRequest(err.Error())
	case errors.Is(err, storage.ErrFileTooLarge):
		return huma.Error413RequestEntityTooLarge(err.Error())
	default:
		return shared.ToHumaError(err, "applicant")
	}
}
