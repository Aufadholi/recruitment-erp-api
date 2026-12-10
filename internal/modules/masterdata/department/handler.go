package department

import (
	"context"
	"errors"
	"net/http"
	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(api huma.API, svc *Service) {
	tags := []string{"Master Data - Departments"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "departments:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "departments:write")}

	huma.Register(api, huma.Operation{
		OperationID: "list-departments",
		Method:      http.MethodGet,
		Path:        "/departments",
		Summary:     "List departments",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *ListInput) (*shared.ListOutput[DepartmentItem], error) {
		items, meta, err := svc.List(ctx, in)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to list departments", err)
		}

		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-department",
		Method:      http.MethodGet,
		Path:        "/departments/{id}",
		Summary:     "Get department detail",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *GetInput) (*DetailOutput, error) {
		item, err := svc.GetByID(ctx, in.ID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, huma.Error404NotFound("department not found")
			}
			return nil, huma.Error500InternalServerError("failed to get department", err)
		}

		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "create-department",
		Method:      http.MethodPost,
		Path:        "/departments",
		Summary:     "Create department",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *CreateInput) (*DetailOutput, error) {
		item, err := svc.Create(ctx, in)
		if err != nil {
			if errors.Is(err, ErrDuplicateCode) {
				return nil, huma.Error409Conflict("department code already exists")
			}
			return nil, huma.Error500InternalServerError("failed to create department", err)
		}

		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-department",
		Method:      http.MethodPatch,
		Path:        "/departments/{id}",
		Summary:     "Update department",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateInput) (*DetailOutput, error) {
		item, err := svc.Update(ctx, in)
		if err != nil {
			switch {
			case errors.Is(err, ErrEmptyUpdate):
				return nil, huma.Error400BadRequest("provide at least one field to update")
			case errors.Is(err, ErrNotFound):
				return nil, huma.Error404NotFound("department not found")
			case errors.Is(err, ErrDuplicateCode):
				return nil, huma.Error409Conflict("department code already exists")
			default:
				return nil, huma.Error500InternalServerError("failed to update department", err)
			}
		}

		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-department",
		Method:        http.MethodDelete,
		Path:          "/departments/{id}",
		Summary:       "Soft delete department",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, huma.Error404NotFound("department not found")
			}
			return nil, huma.Error500InternalServerError("failed to delete department", err)
		}

		return nil, nil
	})
}
