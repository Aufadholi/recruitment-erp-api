package jobposting

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
)

func RegisterAdminRoutes(api huma.API, svc *Service) {
	tags := []string{"Recruitment - Job Postings (Admin)"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "job_postings:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "job_postings:write")}
	requirePublish := huma.Middlewares{auth.RequiredPermission(api, "job_postings:publish")}

	huma.Register(api, huma.Operation{
		OperationID: "list-admin-job-postings",
		Method:      http.MethodGet,
		Path:        "/job-postings",
		Summary:     "List job postings (Admin)",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *AdminListJobPostingsInput) (*shared.ListOutput[AdminJobPostingItem], error) {
		items, meta, err := svc.ListAdmin(ctx, in)
		if err != nil {
			return nil, mapError(err)
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-admin-job-posting",
		Method:      http.MethodGet,
		Path:        "/job-postings/{id}",
		Summary:     "Get job posting detail by ID (Admin)",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*AdminDetailOutput, error) {
		item, err := svc.GetAdminByID(ctx, in.ID)
		if err != nil {
			return nil, mapError(err)
		}
		return &AdminDetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-job-posting",
		Method:        http.MethodPost,
		Path:          "/job-postings",
		Summary:       "Create job posting",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *CreateJobPostingInput) (*AdminDetailOutput, error) {
		actorID, err := actorIDFromContext(ctx)
		if err != nil {
			return nil, err
		}

		item, err := svc.Create(ctx, actorID, in)
		if err != nil {
			return nil, mapError(err)
		}
		return &AdminDetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-job-posting",
		Method:      http.MethodPatch,
		Path:        "/job-postings/{id}",
		Summary:     "Update job posting",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateJobPostingInput) (*AdminDetailOutput, error) {
		actorID, err := actorIDFromContext(ctx)
		if err != nil {
			return nil, err
		}

		item, err := svc.Update(ctx, actorID, in)
		if err != nil {
			return nil, mapError(err)
		}
		return &AdminDetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "change-job-posting-status",
		Method:      http.MethodPatch,
		Path:        "/job-postings/{id}/status",
		Summary:     "Change job posting status (DRAFT, PUBLISHED, CLOSED, ARCHIVED)",
		Tags:        tags,
		Middlewares: requirePublish,
	}, func(ctx context.Context, in *ChangeJobPostingStatusInput) (*AdminDetailOutput, error) {
		actorID, err := actorIDFromContext(ctx)
		if err != nil {
			return nil, err
		}

		item, err := svc.ChangeStatus(ctx, actorID, in.ID, in.Body.Status)
		if err != nil {
			return nil, mapError(err)
		}
		return &AdminDetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-job-posting",
		Method:        http.MethodDelete,
		Path:          "/job-postings/{id}",
		Summary:       "Delete job posting",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			return nil, mapError(err)
		}
		return nil, nil
	})
}

func RegisterPublicRoutes(api huma.API, svc *Service) {
	tags := []string{"Public - Jobs"}

	huma.Register(api, huma.Operation{
		OperationID: "list-public-jobs",
		Method:      http.MethodGet,
		Path:        "/jobs",
		Summary:     "List active published jobs for applicants",
		Tags:        tags,
	}, func(ctx context.Context, in *PublicListJobPostingsInput) (*shared.ListOutput[PublicJobPostingItem], error) {
		items, meta, err := svc.ListPublic(ctx, in)
		if err != nil {
			return nil, mapError(err)
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-public-job-by-slug",
		Method:      http.MethodGet,
		Path:        "/jobs/{slug}",
		Summary:     "Get published job detail by slug",
		Tags:        tags,
	}, func(ctx context.Context, in *PublicSlugPathInput) (*PublicDetailOutput, error) {
		item, err := svc.GetPublicBySlug(ctx, in.Slug)
		if err != nil {
			return nil, mapError(err)
		}
		return &PublicDetailOutput{Body: item}, nil
	})
}

func actorIDFromContext(ctx context.Context) (uuid.UUID, error) {
	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok {
		return uuid.Nil, huma.Error401Unauthorized("unauthorized")
	}
	return claims.UserID, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidReference),
		errors.Is(err, ErrInvalidSalary),
		errors.Is(err, ErrInvalidFilter):
		return huma.Error400BadRequest(err.Error())
	case errors.Is(err, ErrInvalidTransition):
		return huma.Error409Conflict(err.Error())
	default:
		return shared.ToHumaError(err, "job posting")
	}
}
