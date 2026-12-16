package region

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-provinces",
		Method:      http.MethodGet,
		Path:        "/api/v1/regions/provinces",
		Summary:     "List Indonesia Provinces",
		Tags:        []string{"Regions"},
	}, func(ctx context.Context, _ *struct{}) (*RegionListOutput, error) {
		items, err := h.svc.ListProvinces(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to list provinces", err)
		}

		out := &RegionListOutput{}
		out.Body.Data = items
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-regencies",
		Method:      http.MethodGet,
		Path:        "/api/v1/regions/provinces/{province_code}/regencies",
		Summary:     "List Indonesia Regencies",
		Tags:        []string{"Regions"},
	}, func(ctx context.Context, in *ListRegenciesInput) (*RegionListOutput, error) {
		items, err := h.svc.ListRegencies(ctx, in.ProvinceCode)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidProvinceCode):
				return nil, huma.Error400BadRequest(err.Error())
			case errors.Is(err, ErrProvinceNotFound):
				return nil, huma.Error404NotFound(err.Error())
			default:
				return nil, huma.Error500InternalServerError("failed to list regencies", err)
			}
		}

		out := &RegionListOutput{}
		out.Body.Data = items
		return out, nil
	})
}
