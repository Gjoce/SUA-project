package service

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"library/loans/auth"
	"library/loans/model"
	"library/loans/repository"
)

type testLibrary struct {
	mu     sync.Mutex
	status string
}

func (l *testLibrary) MemberActive(context.Context, int64) (bool, error) { return true, nil }

func (l *testLibrary) CopyMatchesBook(context.Context, int64, int64) (bool, error) {
	return true, nil
}

func (l *testLibrary) ChangeCopyStatus(_ context.Context, _ int64, from, to string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.status != from {
		return ErrConflict
	}
	l.status = to
	return nil
}

func setup(t *testing.T) (*gorm.DB, *LoanService, *testLibrary) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "loans.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.Loan{}); err != nil {
		t.Fatal(err)
	}
	library := &testLibrary{status: available}
	return db, NewLoanService(repository.NewLoanRepository(db), library), library
}

func TestCreateRestoresCopyOnWriteFailure(t *testing.T) {
	db, service, library := setup(t)
	ctx := auth.WithClaims(t.Context(), auth.Claims{MemberID: 1, Role: auth.RoleMember})
	rejected := errors.New("write rejected")
	if err := db.Callback().Create().Before("gorm:create").Register("reject loan insert", func(tx *gorm.DB) {
		tx.AddError(rejected)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(ctx, 1, 2, 3); !errors.Is(err, rejected) {
		t.Fatalf("Create error = %v, want write error", err)
	}
	if library.status != available {
		t.Fatalf("copy status = %q, want available", library.status)
	}
}

func TestReturnRestoresCopyOnWriteFailure(t *testing.T) {
	db, service, library := setup(t)
	ctx := auth.WithClaims(t.Context(), auth.Claims{MemberID: 1, Role: auth.RoleMember})
	loan, err := service.Create(ctx, 1, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	rejected := errors.New("write rejected")
	if err := db.Callback().Update().Before("gorm:update").Register("reject loan update", func(tx *gorm.DB) {
		tx.AddError(rejected)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Return(ctx, loan.ID); !errors.Is(err, rejected) {
		t.Fatalf("Return error = %v, want write error", err)
	}
	if library.status != onLoan {
		t.Fatalf("copy status = %q, want on_loan", library.status)
	}
}

func TestOnlyOneConcurrentLoanCanBorrowTheSameCopy(t *testing.T) {
	_, service, _ := setup(t)
	results := make(chan error, 2)
	start := make(chan struct{})
	for _, memberID := range []int64{1, 2} {
		go func() {
			<-start
			ctx := auth.WithClaims(t.Context(), auth.Claims{MemberID: memberID, Role: auth.RoleMember})
			_, err := service.Create(ctx, memberID, 3, 4)
			results <- err
		}()
	}
	close(start)
	successes, conflicts := 0, 0
	for range 2 {
		switch err := <-results; {
		case err == nil:
			successes++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes = %d, conflicts = %d; want one each", successes, conflicts)
	}
}
