package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"library/loans/auth"
	"library/loans/log"
	"library/loans/model"
	"library/loans/repository"
)

const (
	available = "available"
	onLoan    = "on_loan"
)

type Library interface {
	MemberActive(context.Context, int64) (bool, error)
	CopyMatchesBook(context.Context, int64, int64) (bool, error)
	ChangeCopyStatus(context.Context, int64, string, string) error
}

type LoanService struct {
	repo    *repository.LoanRepository
	library Library
	copies  [64]sync.Mutex
}

func NewLoanService(repo *repository.LoanRepository, library Library) *LoanService {
	return &LoanService{repo: repo, library: library}
}

func (s *LoanService) List(ctx context.Context, memberID, bookID int64, status string) ([]model.Loan, error) {
	memberID, err := auth.MemberFilter(ctx, memberID)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, memberID, bookID, status)
}

func (s *LoanService) Get(ctx context.Context, id int64) (*model.Loan, error) {
	loan, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := auth.RequireMember(ctx, loan.MemberID); err != nil {
		return nil, err
	}
	return loan, nil
}

func (s *LoanService) Create(ctx context.Context, memberID, bookID, copyID int64) (*model.Loan, error) {
	if err := auth.RequireMember(ctx, memberID); err != nil {
		return nil, err
	}
	active, err := s.library.MemberActive(ctx, memberID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, fmt.Errorf("%w: member is not active", ErrForbidden)
	}
	unlock := s.lockCopy(copyID)
	defer unlock()
	matches, err := s.library.CopyMatchesBook(ctx, copyID, bookID)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, fmt.Errorf("%w: copy does not belong to this book", ErrInvalid)
	}
	if err := s.library.ChangeCopyStatus(ctx, copyID, available, onLoan); err != nil {
		return nil, err
	}
	loan := &model.Loan{
		MemberID: memberID, BookID: bookID, CopyID: copyID, Status: model.Active,
		DueAt: time.Now().UTC().AddDate(0, 0, 14),
	}
	if err := s.repo.Create(ctx, loan); err != nil {
		return nil, s.compensate(ctx, copyID, onLoan, available, err)
	}
	return loan, nil
}

func (s *LoanService) Return(ctx context.Context, id int64) (*model.Loan, error) {
	loan, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	unlock := s.lockCopy(loan.CopyID)
	defer unlock()
	loan, err = s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if loan.Status != model.Active {
		return nil, fmt.Errorf("%w: loan already returned", ErrConflict)
	}
	if err := s.library.ChangeCopyStatus(ctx, loan.CopyID, onLoan, available); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, id, model.Active, map[string]any{"status": model.Returned}); err != nil {
		return nil, s.compensate(ctx, loan.CopyID, available, onLoan, err)
	}
	loan.Status = model.Returned
	return loan, nil
}

func (s *LoanService) SetDueDate(ctx context.Context, id int64, dueAt time.Time) (*model.Loan, error) {
	loan, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !dueAt.After(time.Now()) {
		return nil, fmt.Errorf("%w: due date must be in the future", ErrInvalid)
	}
	if loan.Status != model.Active {
		return nil, fmt.Errorf("%w: only an active loan has a due date", ErrConflict)
	}
	if err := s.repo.Update(ctx, id, model.Active, map[string]any{"due_at": dueAt.UTC()}); err != nil {
		return nil, err
	}
	loan.DueAt = dueAt.UTC()
	return loan, nil
}

func (s *LoanService) SetNote(ctx context.Context, id int64, note string) (*model.Loan, error) {
	loan, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, id, "", map[string]any{"note": note}); err != nil {
		return nil, err
	}
	loan.Note = note
	return loan, nil
}

func (s *LoanService) Delete(ctx context.Context, id int64) error {
	loan, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if loan.Status != model.Returned {
		return fmt.Errorf("%w: return the copy before deleting the loan", ErrConflict)
	}
	return s.repo.DeleteReturned(ctx, id)
}

func (s *LoanService) Eligible(ctx context.Context, memberID, bookID int64) (bool, error) {
	return s.repo.HasReturned(ctx, memberID, bookID)
}

// Keep local writes and inventory transitions for the same copy in order.
func (s *LoanService) lockCopy(id int64) func() {
	lock := &s.copies[uint64(id)%uint64(len(s.copies))]
	lock.Lock()
	return lock.Unlock
}

func (s *LoanService) compensate(ctx context.Context, copyID int64, from, to string, original error) error {
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.library.ChangeCopyStatus(recovery, copyID, from, to); err != nil {
		log.Logger.ErrorContext(recovery, "inventory compensation failed", "copyID", copyID, "error", err, "original", original)
		return ErrUnavailable
	}
	return original
}
