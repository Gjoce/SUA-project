package handler

import (
	"context"

	"library/inventory/model"
	api "library/inventory/ogen"
)

func (h *Handler) ListLocations(ctx context.Context) ([]api.Location, error) {
	locations, err := h.inventory.ListLocations()
	if err != nil {
		return nil, err
	}
	out := make([]api.Location, len(locations))
	for i := range locations {
		out[i] = *locationToAPI(&locations[i])
	}

	return out, nil
}

func (h *Handler) CreateLocation(ctx context.Context, req *api.LocationInput) (*api.Location, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	l, err := h.inventory.CreateLocation(req.Name, req.Description.Or(""))
	if err != nil {
		return nil, err
	}

	return locationToAPI(l), nil
}

func (h *Handler) UpdateLocation(ctx context.Context, req *api.LocationInput, params api.UpdateLocationParams) (*api.Location, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	l, err := h.inventory.UpdateLocation(params.LocationId, req.Name, req.Description.Or(""))
	if err != nil {
		return nil, err
	}

	return locationToAPI(l), nil
}

func (h *Handler) DeleteLocation(ctx context.Context, params api.DeleteLocationParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.inventory.DeleteLocation(params.LocationId)
}

func locationToAPI(l *model.Location) *api.Location {
	out := &api.Location{ID: l.ID, Name: l.Name}
	if l.Description != "" {
		out.Description = api.NewOptString(l.Description)
	}

	return out
}
