package handler

import (
	"context"

	"library/reservations/model"
	api "library/reservations/ogen"
)

func (h *Handler) ListReservations(ctx context.Context, params api.ListReservationsParams) ([]api.Reservation, error) {
	rows, err := h.reservations.List(ctx, params.MemberId.Or(0))
	if err != nil {
		return nil, err
	}
	out := make([]api.Reservation, len(rows))
	for i := range rows {
		out[i] = *reservationToAPI(&rows[i])
	}
	return out, nil
}

func (h *Handler) CreateReservation(ctx context.Context, req *api.ReservationInput) (*api.Reservation, error) {
	row, err := h.reservations.Create(ctx, req.MemberId, req.BookId)
	if err != nil {
		return nil, err
	}
	return reservationToAPI(row), nil
}

func (h *Handler) GetReservation(ctx context.Context, params api.GetReservationParams) (*api.Reservation, error) {
	row, err := h.reservations.Get(ctx, params.ReservationId)
	if err != nil {
		return nil, err
	}
	return reservationToAPI(row), nil
}

func (h *Handler) UpdateReservation(ctx context.Context, req *api.NoteInput, params api.UpdateReservationParams) (*api.Reservation, error) {
	row, err := h.reservations.SetNote(ctx, params.ReservationId, req.Note)
	if err != nil {
		return nil, err
	}
	return reservationToAPI(row), nil
}

func (h *Handler) SetReservationNotification(ctx context.Context, req *api.NotificationInput, params api.SetReservationNotificationParams) (*api.Reservation, error) {
	row, err := h.reservations.SetNotification(ctx, params.ReservationId, req.Notify)
	if err != nil {
		return nil, err
	}
	return reservationToAPI(row), nil
}

func (h *Handler) CancelReservation(ctx context.Context, params api.CancelReservationParams) (*api.Reservation, error) {
	row, err := h.reservations.Cancel(ctx, params.ReservationId)
	if err != nil {
		return nil, err
	}
	return reservationToAPI(row), nil
}

func (h *Handler) DeleteReservation(ctx context.Context, params api.DeleteReservationParams) error {
	_, err := h.reservations.Cancel(ctx, params.ReservationId)
	return err
}

func (h *Handler) ClearReservationNote(ctx context.Context, params api.ClearReservationNoteParams) error {
	_, err := h.reservations.SetNote(ctx, params.ReservationId, "")
	return err
}

func reservationToAPI(row *model.Reservation) *api.Reservation {
	return &api.Reservation{
		ID: row.ID, MemberId: row.MemberID, BookId: row.BookID,
		Status: api.ReservationStatus(row.Status), Note: row.Note, Notify: row.Notify, CreatedAt: row.CreatedAt,
	}
}
