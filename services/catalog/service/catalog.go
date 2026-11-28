package service

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"library/catalog/model"
	"library/catalog/repository"
)

type CatalogService struct {
	books  *repository.BookRepository
	genres *repository.GenreRepository
}

func NewCatalogService(books *repository.BookRepository, genres *repository.GenreRepository) *CatalogService {
	return &CatalogService{books: books, genres: genres}
}

type BookInput struct {
	Title         string
	Author        string
	Isbn          string
	PublishedYear *int
	GenreID       *int64
}

func (s *CatalogService) ListBooks(query string, genreID int64) ([]model.Book, error) {
	return s.books.List(strings.TrimSpace(query), genreID)
}

func (s *CatalogService) GetBook(id int64) (*model.Book, error) {
	b, err := s.books.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: book %d", ErrNotFound, id)
	}

	return b, err
}

func (s *CatalogService) CreateBook(in BookInput) (*model.Book, error) {
	return s.saveBook(&model.Book{}, in)
}

func (s *CatalogService) UpdateBook(id int64, in BookInput) (*model.Book, error) {
	b, err := s.GetBook(id)
	if err != nil {
		return nil, err
	}

	return s.saveBook(b, in)
}

func (s *CatalogService) saveBook(b *model.Book, in BookInput) (*model.Book, error) {
	b.Title = strings.TrimSpace(in.Title)
	b.Author = strings.TrimSpace(in.Author)
	b.Isbn = strings.TrimSpace(in.Isbn)
	b.PublishedYear = in.PublishedYear
	b.GenreID = in.GenreID
	b.Genre = nil

	if in.GenreID != nil {
		g, err := s.genres.FindByID(*in.GenreID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: genre %d does not exist", ErrInvalid, *in.GenreID)
		}

		if err != nil {
			return nil, err
		}

		b.Genre = g
	}

	if err := s.books.Save(b); err != nil {
		return nil, fmt.Errorf("save book: %w", err)
	}

	return b, nil
}

func (s *CatalogService) DeleteBook(id int64) error {
	err := s.books.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: book %d", ErrNotFound, id)
	}

	return err
}

func (s *CatalogService) ListGenres() ([]model.Genre, error) {
	return s.genres.List()
}

func (s *CatalogService) CreateGenre(name string) (*model.Genre, error) {
	return s.saveGenre(&model.Genre{}, name)
}

func (s *CatalogService) UpdateGenre(id int64, name string) (*model.Genre, error) {
	g, err := s.genres.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: genre %d", ErrNotFound, id)
	}

	if err != nil {
		return nil, err
	}

	return s.saveGenre(g, name)
}

func (s *CatalogService) saveGenre(g *model.Genre, name string) (*model.Genre, error) {
	g.Name = strings.TrimSpace(name)
	if err := s.genres.Save(g); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: genre %q already exists", ErrConflict, g.Name)
		}

		return nil, fmt.Errorf("save genre: %w", err)
	}

	return g, nil
}

func (s *CatalogService) DeleteGenre(id int64) error {
	n, err := s.books.CountByGenre(id)
	if err != nil {
		return err
	}

	if n > 0 {
		return fmt.Errorf("%w: genre is used by %d book(s)", ErrConflict, n)
	}

	err = s.genres.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: genre %d", ErrNotFound, id)
	}

	return err
}
