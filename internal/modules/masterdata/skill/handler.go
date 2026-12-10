package skill

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/shared"
)

func RegisterRoutes(api huma.API, svc *Service) {
	tags := []string{"Master Data - Skills"}
	requireRead := huma.Middlewares{auth.RequiredPermission(api, "skills:read")}
	requireWrite := huma.Middlewares{auth.RequiredPermission(api, "skills:write")}

	huma.Register(api, huma.Operation{
		OperationID: "list-skills",
		Method:      http.MethodGet,
		Path:        "/skills",
		Summary:     "List skills",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *ListInput) (*shared.ListOutput[SkillItem], error) {
		items, meta, err := svc.List(ctx, in)
		if err != nil {
			return nil, shared.ToHumaError(err, "skill")
		}
		return shared.NewListOutput(items, meta), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-skill",
		Method:      http.MethodGet,
		Path:        "/skills/{id}",
		Summary:     "Get skill by ID",
		Tags:        tags,
		Middlewares: requireRead,
	}, func(ctx context.Context, in *shared.IDPathInput) (*DetailOutput, error) {
		item, err := svc.GetByID(ctx, in.ID)
		if err != nil {
			return nil, shared.ToHumaError(err, "skill")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-skill",
		Method:        http.MethodPost,
		Path:          "/skills",
		Summary:       "Create skill",
		DefaultStatus: http.StatusCreated,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *CreateInput) (*DetailOutput, error) {
		item, err := svc.Create(ctx, in)
		if err != nil {
			if errors.Is(err, ErrInvalidSlug) {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return nil, shared.ToHumaError(err, "skill")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-skill",
		Method:      http.MethodPatch,
		Path:        "/skills/{id}",
		Summary:     "Update skill",
		Tags:        tags,
		Middlewares: requireWrite,
	}, func(ctx context.Context, in *UpdateInput) (*DetailOutput, error) {
		item, err := svc.Update(ctx, in)
		if err != nil {
			if errors.Is(err, ErrInvalidSlug) {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return nil, shared.ToHumaError(err, "skill")
		}
		return &DetailOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-skill",
		Method:        http.MethodDelete,
		Path:          "/skills/{id}",
		Summary:       "Delete skill",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
		Middlewares:   requireWrite,
	}, func(ctx context.Context, in *shared.IDPathInput) (*struct{}, error) {
		if err := svc.Delete(ctx, in.ID); err != nil {
			return nil, shared.ToHumaError(err, "skill")
		}
		return nil, nil
	})
}
