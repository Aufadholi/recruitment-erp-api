package joblevel

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
)

func RegisterRoutes(api huma.API, svc *Service) {
	tags := []string{"Master Data - Job Levels"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "job_levels:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "job_levels:write")}

	huma.Register(api, huma.Operation{
		OperationID: "list-job-levels",
		Method:      http.MethodGet,
		Path:        "/job-levels",
		Summary:     "List job levels",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *ListInput) (*shared.ListOutput[JobLevelItem], error) {
		items, meta, err := svc.List(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job level")
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-job-level",
		Method:      http.MethodGet,
		Path:        "/job-levels/{id}",
		Summary:     "Get job level by ID",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*DetailOutput, error) {
		item, err := svc.GetByID(ctx, in.ID)
		if err != nil {
			return nil, shared.ToHumaError(err, "job level")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-job-level",
		Method:        http.MethodPost,
		Path:          "/job-levels",
		Summary:       "Create job level",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *CreateInput) (*DetailOutput, error) {
		item, err := svc.Create(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job level")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-job-level",
		Method:      http.MethodPatch,
		Path:        "/job-levels/{id}",
		Summary:     "Update job level",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateInput) (*DetailOutput, error) {
		item, err := svc.Update(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job level")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-job-level",
		Method:        http.MethodDelete,
		Path:          "/job-levels/{id}",
		Summary:       "Delete job level",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			return nil, shared.ToHumaError(err, "job level")
		}
		return nil, nil
	})
}
