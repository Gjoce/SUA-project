package handler

import (
	"context"

	"library/loans/model"
	api "library/loans/ogen"
)

func (h *Handler) ListLoans(ctx context.Context, params api.ListLoansParams) ([]api.Loan, error) {
	rows, err := h.loans.List(ctx, params.MemberId.Or(0), params.BookId.Or(0), string(params.Status.Or("")))
	if err != nil {
		return nil, err
	}
	out := make([]api.Loan, len(rows))
	for i := range rows {
		out[i] = *loanToAPI(&rows[i])
	}
	return out, nil
}

func (h *Handler) CreateLoan(ctx context.Context, req *api.LoanInput) (*api.Loan, error) {
	row, err := h.loans.Create(ctx, req.MemberId, req.BookId, req.CopyId)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) GetLoan(ctx context.Context, params api.GetLoanParams) (*api.Loan, error) {
	row, err := h.loans.Get(ctx, params.LoanId)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) UpdateLoan(ctx context.Context, req *api.LoanUpdate, params api.UpdateLoanParams) (*api.Loan, error) {
	row, err := h.loans.SetDueDate(ctx, params.LoanId, req.DueAt)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) SetLoanNote(ctx context.Context, req *api.NoteInput, params api.SetLoanNoteParams) (*api.Loan, error) {
	row, err := h.loans.SetNote(ctx, params.LoanId, req.Note)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) ReturnLoan(ctx context.Context, params api.ReturnLoanParams) (*api.Loan, error) {
	row, err := h.loans.Return(ctx, params.LoanId)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) ReturnLoanLegacy(ctx context.Context, params api.ReturnLoanLegacyParams) (*api.Loan, error) {
	row, err := h.loans.Return(ctx, params.LoanId)
	if err != nil {
		return nil, err
	}
	return loanToAPI(row), nil
}

func (h *Handler) DeleteLoan(ctx context.Context, params api.DeleteLoanParams) error {
	return h.loans.Delete(ctx, params.LoanId)
}

func (h *Handler) ClearLoanNote(ctx context.Context, params api.ClearLoanNoteParams) error {
	_, err := h.loans.SetNote(ctx, params.LoanId, "")
	return err
}

func loanToAPI(row *model.Loan) *api.Loan {
	return &api.Loan{
		ID: row.ID, MemberId: row.MemberID, BookId: row.BookID, CopyId: row.CopyID,
		Status: api.LoanStatus(row.Status), DueAt: row.DueAt, CreatedAt: row.CreatedAt, Note: row.Note,
	}
}
