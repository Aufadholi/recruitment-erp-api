package employmenttype

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
)

func RegisterRoutes(api huma.API, svc *Service) {
	tags := []string{"Master Data - Employment Types"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "employment-types:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "employment-types:write")}

	huma.Register(api, huma.Operation{
		OperationID: "list-employment-types",
		Method:      http.MethodGet,
		Path:        "/employment-types",
		Summary:     "List employment types",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *ListInput) (*shared.ListOutput[EmploymentTypeItem], error) {
		items, meta, err := svc.List(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-employment-type",
		Method:      http.MethodGet,
		Path:        "/employment-types/{id}",
		Summary:     "Get employment type detail",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*DetailOutput, error) {
		items, err := svc.GetByID(ctx, in.ID)
		if err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		return &DetailOutput{Body: items}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-employment-type",
		Method:        http.MethodPost,
		Path:          "/employment-types",
		Summary:       "Create employment type",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *CreateInput) (*DetailOutput, error) {
		item, err := svc.Create(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-employment-type",
		Method:      http.MethodPatch,
		Path:        "/employment-types/{id}",
		Summary:     "Update employment type",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateInput) (*DetailOutput, error) {
		item, err := svc.Update(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-employment-type",
		Method:        http.MethodDelete,
		Path:          "/employment-types/{id}",
		Summary:       "Delete employment type",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			return nil, shared.ToHumaError(err, "employment type")
		}
		return nil, nil
	})
}
