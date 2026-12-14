package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"library/inventory/client"
	"library/inventory/log"
	"library/inventory/model"
	"library/inventory/repository"
)

type InventoryService struct {
	copies    *repository.CopyRepository
	locations *repository.LocationRepository
	catalog   *client.CatalogClient
}

func NewInventoryService(copies *repository.CopyRepository, locations *repository.LocationRepository, catalog *client.CatalogClient) *InventoryService {
	return &InventoryService{copies: copies, locations: locations, catalog: catalog}
}

type CopyInput struct {
	BookID     int64
	Barcode    *string
	LocationID *int64
}

type Availability struct {
	BookID       int64
	Total        int64
	AvailableIDs []int64
}

func (s *InventoryService) Availability(bookID int64) (*Availability, error) {
	total, ids, err := s.copies.Availability(bookID)
	if err != nil {
		return nil, err
	}

	return &Availability{BookID: bookID, Total: total, AvailableIDs: ids}, nil
}

func (s *InventoryService) ListCopies(bookID int64, status string) ([]model.Copy, error) {
	return s.copies.List(bookID, status)
}

func (s *InventoryService) GetCopy(id int64) (*model.Copy, error) {
	c, err := s.copies.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: copy %d", ErrNotFound, id)
	}

	return c, err
}

func (s *InventoryService) CreateCopy(ctx context.Context, in CopyInput) (*model.Copy, error) {
	return s.saveCopy(ctx, &model.Copy{Status: model.StatusAvailable}, in)
}

func (s *InventoryService) UpdateCopy(ctx context.Context, id int64, in CopyInput) (*model.Copy, error) {
	c, err := s.GetCopy(id)
	if err != nil {
		return nil, err
	}

	return s.saveCopy(ctx, c, in)
}

func (s *InventoryService) saveCopy(ctx context.Context, c *model.Copy, in CopyInput) (*model.Copy, error) {
	if c.BookID != in.BookID {
		exists, err := s.catalog.BookExists(ctx, in.BookID)
		if err != nil {
			log.Logger.ErrorContext(ctx, "catalog unreachable", "error", err)

			return nil, fmt.Errorf("%w: catalog service is unreachable", ErrUnavailable)
		}
		if !exists {
			return nil, fmt.Errorf("%w: book %d is not in the catalog", ErrNotFound, in.BookID)
		}
	}

	c.BookID = in.BookID
	c.Barcode = nil
	if in.Barcode != nil && strings.TrimSpace(*in.Barcode) != "" {
		b := strings.TrimSpace(*in.Barcode)
		c.Barcode = &b
	}
	c.LocationID = in.LocationID
	c.Location = nil
	if in.LocationID != nil {
		l, err := s.locations.FindByID(*in.LocationID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: location %d does not exist", ErrInvalid, *in.LocationID)
		}
		if err != nil {
			return nil, err
		}
		c.Location = l
	}

	if err := s.copies.Save(c); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: barcode already in use", ErrConflict)
		}

		return nil, fmt.Errorf("save copy: %w", err)
	}

	return c, nil
}

func (s *InventoryService) SetStatus(id int64, status, expected string) (*model.Copy, error) {
	n, err := s.copies.UpdateStatus(id, status, expected)
	if err != nil {
		return nil, fmt.Errorf("update copy status: %w", err)
	}
	c, err := s.GetCopy(id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: copy %d is %s, expected %s", ErrConflict, id, c.Status, expected)
	}

	return c, nil
}

func (s *InventoryService) DeleteCopy(id int64) error {
	c, err := s.GetCopy(id)
	if err != nil {
		return err
	}
	if c.Status == model.StatusOnLoan {
		return fmt.Errorf("%w: copy %d is on loan", ErrConflict, id)
	}

	return s.copies.Delete(id)
}

func (s *InventoryService) ListLocations() ([]model.Location, error) {
	return s.locations.List()
}

func (s *InventoryService) CreateLocation(name, description string) (*model.Location, error) {
	return s.saveLocation(&model.Location{}, name, description)
}

func (s *InventoryService) UpdateLocation(id int64, name, description string) (*model.Location, error) {
	l, err := s.locations.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: location %d", ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}

	return s.saveLocation(l, name, description)
}

func (s *InventoryService) saveLocation(l *model.Location, name, description string) (*model.Location, error) {
	l.Name = strings.TrimSpace(name)
	l.Description = strings.TrimSpace(description)
	if err := s.locations.Save(l); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: location %q already exists", ErrConflict, l.Name)
		}

		return nil, fmt.Errorf("save location: %w", err)
	}

	return l, nil
}

func (s *InventoryService) DeleteLocation(id int64) error {
	n, err := s.copies.CountByLocation(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("%w: %d copies are shelved here", ErrConflict, n)
	}
	err = s.locations.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: location %d", ErrNotFound, id)
	}

	return err
}
