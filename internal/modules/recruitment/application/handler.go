package application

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

func RegisterPortalRoutes(portalAPI huma.API, svc *Service) {
	tags := []string{"Portal - Applications"}

	huma.Register(portalAPI, huma.Operation{
		OperationID:   "portal-submit-application",
		Method:        http.MethodPost,
		Path:          "/applications",
		Summary:       "Submit job application using completed applicant profile",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
	}, func(ctx context.Context, in *SubmitApplicationInput) (*PortalApplicationDetailOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		detail, err := svc.Submit(ctx, applicantID, in.Body.JobPostingID)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		return &PortalApplicationDetailOutput{Body: detail}, nil
	})

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-list-applications",
		Method:      http.MethodGet,
		Path:        "/applications",
		Summary:     "List authenticated applicant applications",
		Tags:        tags,
	}, func(ctx context.Context, in *PortalListInput) (*PortalApplicationListOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		items, meta, err := svc.ListPortal(ctx, applicantID, in)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		out := &PortalApplicationListOutput{}
		out.Body.Data = items
		out.Body.Meta = meta
		return out, nil
	})

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-get-application",
		Method:      http.MethodGet,
		Path:        "/applications/{id}",
		Summary:     "Get applicant application detail with progress status logs",
		Tags:        tags,
	}, func(ctx context.Context, in *shared.IDPathInput) (*PortalApplicationDetailOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		detail, err := svc.GetPortalDetail(ctx, applicantID, in.ID)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		return &PortalApplicationDetailOutput{Body: detail}, nil
	})

	huma.Register(portalAPI, huma.Operation{
		OperationID: "portal-withdraw-application",
		Method:      http.MethodPost,
		Path:        "/applications/{id}/withdraw",
		Summary:     "Withdraw an active application (records previous stage in status_last)",
		Tags:        tags,
	}, func(ctx context.Context, in *WithdrawApplicationInput) (*PortalApplicationDetailOutput, error) {
		applicantID, ok := auth.ApplicantIDFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		detail, err := svc.Withdraw(ctx, applicantID, in.ID, in.Body.Note)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		return &PortalApplicationDetailOutput{Body: detail}, nil
	})
}

func RegisterAdminRoutes(adminAPI huma.API, svc *Service) {
	tags := []string{"Admin Recruitment - Applications"}
	requireRead := huma.Middlewares{auth.RequiredPermission(adminAPI, "applications:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(adminAPI, "applications:write")}

	huma.Register(adminAPI, huma.Operation{
		OperationID: "admin-list-applications",
		Method:      http.MethodGet,
		Path:        "/applications",
		Summary:     "List all job applications with filters",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *AdminListInput) (*AdminApplicationListOutput, error) {
		items, meta, err := svc.ListAdmin(ctx, in)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		out := &AdminApplicationListOutput{}
		out.Body.Data = items
		out.Body.Meta = meta
		return out, nil
	})

	huma.Register(adminAPI, huma.Operation{
		OperationID: "admin-get-application",
		Method:      http.MethodGet,
		Path:        "/applications/{id}",
		Summary:     "Get application detail including profile snapshot and status logs",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*AdminApplicationDetailOutput, error) {
		detail, err := svc.GetAdminDetail(ctx, in.ID)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		return &AdminApplicationDetailOutput{Body: detail}, nil
	})

	huma.Register(adminAPI, huma.Operation{
		OperationID: "admin-update-application-status",
		Method:      http.MethodPatch,
		Path:        "/applications/{id}/status",
		Summary:     "Advance or reject application status (updates status_last automatically on REJECTED)",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *AdminUpdateStatusInput) (*AdminApplicationDetailOutput, error) {
		claims, ok := auth.ClaimsFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		detail, err := svc.UpdateStatusAdmin(ctx, claims.UserID, in.ID, in.Body.Status, in.Body.Note)
		if err != nil {
			return nil, mapApplicationError(err)
		}
		return &AdminApplicationDetailOutput{Body: detail}, nil
	})

	huma.Register(adminAPI, huma.Operation{
		OperationID: "admin-download-application-file",
		Method:      http.MethodGet,
		Path:        "/applications/{id}/files/{file_id}",
		Summary:     "Download CV or profile photo attached to an application",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *AdminFilePathInput) (*FileDownloadOutput, error) {
		meta, data, err := svc.DownloadApplicationFileAdmin(ctx, in.ID, in.FileID)
		if err != nil {
			return nil, mapApplicationError(err)
		}

		disposition := "inline"
		if meta.FileKind == string(storage.FileKindCV) {
			disposition = fmt.Sprintf(`inline; filename="%s"`, sanitizeFileName(meta.OriginalName, "cv.pdf"))
		}

		return &FileDownloadOutput{
			ContentType:        meta.MimeType,
			ContentDisposition: disposition,
			CacheControl:       "private, max-age=300",
			Body:               data,
		}, nil
	})
}

func mapApplicationError(err error) error {
	switch {
	case errors.Is(err, ErrAlreadyApplied):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, ErrJobNotAvailable),
		errors.Is(err, ErrProfileIncomplete),
		errors.Is(err, ErrInvalidFilter),
		errors.Is(err, ErrInvalidTransition),
		errors.Is(err, ErrTerminalStatus):
		return huma.Error400BadRequest(err.Error())
	default:
		return shared.ToHumaError(err, "application")
	}
}
