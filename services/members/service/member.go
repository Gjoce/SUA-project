package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"library/members/auth"
	"library/members/model"
	"library/members/repository"
)

const tokenTTL = time.Hour

type MemberService struct {
	repo      *repository.MemberRepository
	jwtSecret []byte
}

func NewMemberService(repo *repository.MemberRepository, jwtSecret []byte) *MemberService {
	return &MemberService{repo: repo, jwtSecret: jwtSecret}
}

type UpdateInput struct {
	Name   string
	Email  string
	Role   string
	Status string
}

func (s *MemberService) Register(name, email, password string) (*model.Member, error) {
	return s.Create(name, email, password, model.RoleMember)
}

func (s *MemberService) Create(name, email, password, role string) (*model.Member, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	m := &model.Member{
		Name:         strings.TrimSpace(name),
		Email:        normalizeEmail(email),
		PasswordHash: string(hash),
		Role:         role,
		Status:       model.StatusActive,
	}
	if err := s.repo.Create(m); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: email already registered", ErrConflict)
		}

		return nil, fmt.Errorf("create member: %w", err)
	}

	return m, nil
}

func (s *MemberService) Login(email, password string) (string, int, error) {
	m, err := s.repo.FindByEmail(normalizeEmail(email))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", 0, fmt.Errorf("%w: wrong email or password", ErrUnauthorized)
	}
	if err != nil {
		return "", 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(m.PasswordHash), []byte(password)) != nil {
		return "", 0, fmt.Errorf("%w: wrong email or password", ErrUnauthorized)
	}
	if m.Status != model.StatusActive {
		return "", 0, fmt.Errorf("%w: membership is suspended", ErrForbidden)
	}

	token, err := auth.Issue(s.jwtSecret, m.ID, m.Name, m.Role, tokenTTL)
	if err != nil {
		return "", 0, fmt.Errorf("sign token: %w", err)
	}

	return token, int(tokenTTL.Seconds()), nil
}

func (s *MemberService) EnsureLibrarian(email, password string) (bool, error) {
	n, err := s.repo.CountByRole(model.RoleLibrarian)
	if err != nil || n > 0 {
		return false, err
	}
	if _, err := s.Create("Librarian", email, password, model.RoleLibrarian); err != nil {
		return false, err
	}

	return true, nil
}

func (s *MemberService) Get(id int64) (*model.Member, error) {
	m, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: member %d", ErrNotFound, id)
	}

	return m, err
}

func (s *MemberService) List(query, status string) ([]model.Member, error) {
	return s.repo.List(strings.TrimSpace(query), status)
}

func (s *MemberService) Update(id int64, in UpdateInput) (*model.Member, error) {
	m, err := s.Get(id)
	if err != nil {
		return nil, err
	}

	m.Name = strings.TrimSpace(in.Name)
	m.Email = normalizeEmail(in.Email)
	if in.Role != "" {
		m.Role = in.Role
	}
	if in.Status != "" {
		m.Status = in.Status
	}
	if err := s.repo.Update(m); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: email already registered", ErrConflict)
		}

		return nil, fmt.Errorf("update member: %w", err)
	}

	return m, nil
}

func (s *MemberService) ChangePassword(id int64, current, next string) error {
	m, err := s.Get(id)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(m.PasswordHash), []byte(current)) != nil {
		return fmt.Errorf("%w: current password is wrong", ErrInvalid)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	m.PasswordHash = string(hash)

	return s.repo.Update(m)
}

func (s *MemberService) Delete(id int64) error {
	err := s.repo.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: member %d", ErrNotFound, id)
	}

	return err
}

func (s *MemberService) DeleteByStatus(status string) error {
	return s.repo.DeleteByStatus(status)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
