package handler

import (
	"context"

	"library/catalog/model"
	api "library/catalog/ogen"
	"library/catalog/service"
)

func (h *Handler) ListBooks(ctx context.Context, params api.ListBooksParams) ([]api.Book, error) {
	books, err := h.catalog.ListBooks(params.Query.Or(""), params.GenreId.Or(0))
	if err != nil {
		return nil, err
	}
	out := make([]api.Book, len(books))
	for i := range books {
		out[i] = *bookToAPI(&books[i])
	}

	return out, nil
}

func (h *Handler) GetBook(ctx context.Context, params api.GetBookParams) (*api.Book, error) {
	b, err := h.catalog.GetBook(params.BookId)
	if err != nil {
		return nil, err
	}

	return bookToAPI(b), nil
}

func (h *Handler) CreateBook(ctx context.Context, req *api.BookInput) (*api.Book, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	b, err := h.catalog.CreateBook(bookInput(req))
	if err != nil {
		return nil, err
	}

	return bookToAPI(b), nil
}

func (h *Handler) UpdateBook(ctx context.Context, req *api.BookInput, params api.UpdateBookParams) (*api.Book, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	b, err := h.catalog.UpdateBook(params.BookId, bookInput(req))
	if err != nil {
		return nil, err
	}

	return bookToAPI(b), nil
}

func (h *Handler) DeleteBook(ctx context.Context, params api.DeleteBookParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.catalog.DeleteBook(params.BookId)
}

func bookInput(req *api.BookInput) service.BookInput {
	in := service.BookInput{Title: req.Title, Author: req.Author, Isbn: req.Isbn.Or("")}
	if v, ok := req.PublishedYear.Get(); ok {
		in.PublishedYear = &v
	}
	if v, ok := req.GenreId.Get(); ok {
		in.GenreID = &v
	}

	return in
}

func bookToAPI(b *model.Book) *api.Book {
	out := &api.Book{ID: b.ID, Title: b.Title, Author: b.Author}
	if b.Isbn != "" {
		out.Isbn = api.NewOptString(b.Isbn)
	}
	if b.PublishedYear != nil {
		out.PublishedYear = api.NewOptInt(*b.PublishedYear)
	}
	if b.GenreID != nil {
		out.GenreId = api.NewOptInt64(*b.GenreID)
	}
	if b.Genre != nil {
		out.Genre = api.NewOptString(b.Genre.Name)
	}

	return out
}
