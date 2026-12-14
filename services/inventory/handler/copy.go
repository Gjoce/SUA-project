package handler

import (
	"context"
	"fmt"

	"library/inventory/auth"
	"library/inventory/model"
	api "library/inventory/ogen"
	"library/inventory/service"
)

func (h *Handler) GetAvailability(ctx context.Context, params api.GetAvailabilityParams) (*api.Availability, error) {
	a, err := h.inventory.Availability(params.BookId)
	if err != nil {
		return nil, err
	}

	return &api.Availability{
		BookId:           a.BookID,
		TotalCopies:      int(a.Total),
		AvailableCopies:  len(a.AvailableIDs),
		AvailableCopyIds: a.AvailableIDs,
	}, nil
}

func (h *Handler) ListCopies(ctx context.Context, params api.ListCopiesParams) ([]api.Copy, error) {
	copies, err := h.inventory.ListCopies(params.BookId.Or(0), string(params.Status.Or("")))
	if err != nil {
		return nil, err
	}
	out := make([]api.Copy, len(copies))
	for i := range copies {
		out[i] = *copyToAPI(&copies[i])
	}

	return out, nil
}

func (h *Handler) GetCopy(ctx context.Context, params api.GetCopyParams) (*api.Copy, error) {
	c, err := h.inventory.GetCopy(params.CopyId)
	if err != nil {
		return nil, err
	}

	return copyToAPI(c), nil
}

func (h *Handler) CreateCopy(ctx context.Context, req *api.CopyInput) (*api.Copy, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	c, err := h.inventory.CreateCopy(ctx, copyInput(req))
	if err != nil {
		return nil, err
	}

	return copyToAPI(c), nil
}

func (h *Handler) UpdateCopy(ctx context.Context, req *api.CopyInput, params api.UpdateCopyParams) (*api.Copy, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	c, err := h.inventory.UpdateCopy(ctx, params.CopyId, copyInput(req))
	if err != nil {
		return nil, err
	}

	return copyToAPI(c), nil
}

func (h *Handler) SetCopyStatus(ctx context.Context, req *api.CopyStatusChange, params api.SetCopyStatusParams) (*api.Copy, error) {
	status, expected := req.Status, req.ExpectedStatus.Or("")
	borrow := status == api.CopyStatusOnLoan && expected == api.CopyStatusAvailable
	giveBack := status == api.CopyStatusAvailable && expected == api.CopyStatusOnLoan
	if auth.FromContext(ctx).Role != auth.RoleLibrarian && !borrow && !giveBack {
		return nil, fmt.Errorf("%w: members can only borrow or return a copy", service.ErrForbidden)
	}

	c, err := h.inventory.SetStatus(params.CopyId, string(status), string(expected))
	if err != nil {
		return nil, err
	}

	return copyToAPI(c), nil
}

func (h *Handler) DeleteCopy(ctx context.Context, params api.DeleteCopyParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.inventory.DeleteCopy(params.CopyId)
}

func copyInput(req *api.CopyInput) service.CopyInput {
	in := service.CopyInput{BookID: req.BookId}
	if v, ok := req.Barcode.Get(); ok {
		in.Barcode = &v
	}
	if v, ok := req.LocationId.Get(); ok {
		in.LocationID = &v
	}

	return in
}

func copyToAPI(c *model.Copy) *api.Copy {
	out := &api.Copy{ID: c.ID, BookId: c.BookID, Status: api.CopyStatus(c.Status)}
	if c.Barcode != nil {
		out.Barcode = api.NewOptString(*c.Barcode)
	}
	if c.LocationID != nil {
		out.LocationId = api.NewOptInt64(*c.LocationID)
	}
	if c.Location != nil {
		out.Location = api.NewOptString(c.Location.Name)
	}

	return out
}
