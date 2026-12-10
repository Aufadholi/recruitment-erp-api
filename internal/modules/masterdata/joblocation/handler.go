package joblocation

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
)

func RegisterRoutes(api huma.API, svc *Service) {
	tags := []string{"Master Data - Job Locations"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "job_locations:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "job_locations:write")}

	huma.Register(api, huma.Operation{
		OperationID: "list-job-locations",
		Method:      http.MethodGet,
		Path:        "/job-locations",
		Summary:     "List job locations",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *ListInput) (*shared.ListOutput[JobLocationItem], error) {
		items, meta, err := svc.List(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job location")
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-job-location",
		Method:      http.MethodGet,
		Path:        "/job-locations/{id}",
		Summary:     "Get job location by ID",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*DetailOutput, error) {
		item, err := svc.GetByID(ctx, in.ID)
		if err != nil {
			return nil, shared.ToHumaError(err, "job location")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-job-location",
		Method:        http.MethodPost,
		Path:          "/job-locations",
		Summary:       "Create job location",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *CreateInput) (*DetailOutput, error) {
		item, err := svc.Create(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job location")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-job-location",
		Method:      http.MethodPatch,
		Path:        "/job-locations/{id}",
		Summary:     "Update job location",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateInput) (*DetailOutput, error) {
		item, err := svc.Update(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "job location")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-job-location",
		Method:        http.MethodDelete,
		Path:          "/job-locations/{id}",
		Summary:       "Delete job location",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			return nil, shared.ToHumaError(err, "job location")
		}
		return nil, nil
	})
}
