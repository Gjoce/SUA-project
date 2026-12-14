package handler

import (
	"context"

	api "library/catalog/ogen"
)

func (h *Handler) ListGenres(ctx context.Context) ([]api.Genre, error) {
	genres, err := h.catalog.ListGenres()
	if err != nil {
		return nil, err
	}
	out := make([]api.Genre, len(genres))
	for i, g := range genres {
		out[i] = api.Genre{ID: g.ID, Name: g.Name}
	}

	return out, nil
}

func (h *Handler) CreateGenre(ctx context.Context, req *api.GenreInput) (*api.Genre, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	g, err := h.catalog.CreateGenre(req.Name)
	if err != nil {
		return nil, err
	}

	return &api.Genre{ID: g.ID, Name: g.Name}, nil
}

func (h *Handler) UpdateGenre(ctx context.Context, req *api.GenreInput, params api.UpdateGenreParams) (*api.Genre, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	g, err := h.catalog.UpdateGenre(params.GenreId, req.Name)
	if err != nil {
		return nil, err
	}

	return &api.Genre{ID: g.ID, Name: g.Name}, nil
}

func (h *Handler) DeleteGenre(ctx context.Context, params api.DeleteGenreParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.catalog.DeleteGenre(params.GenreId)
}
