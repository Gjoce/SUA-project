package handler

import (
	"context"
	"fmt"

	"library/members/auth"
	"library/members/model"
	api "library/members/ogen"
	"library/members/service"
)

func (h *Handler) Register(ctx context.Context, req *api.RegisterRequest) (*api.Member, error) {
	m, err := h.members.Register(req.Name, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return memberToAPI(m), nil
}

func (h *Handler) Login(ctx context.Context, req *api.LoginRequest) (*api.TokenResponse, error) {
	token, expiresIn, err := h.members.Login(req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return &api.TokenResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: expiresIn}, nil
}

func (h *Handler) GetMe(ctx context.Context) (*api.Member, error) {
	m, err := h.members.Get(auth.FromContext(ctx).MemberID)
	if err != nil {
		return nil, err
	}

	return memberToAPI(m), nil
}

func (h *Handler) ListMembers(ctx context.Context, params api.ListMembersParams) ([]api.Member, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	members, err := h.members.List(params.Query.Or(""), string(params.Status.Or("")))
	if err != nil {
		return nil, err
	}
	out := make([]api.Member, len(members))
	for i := range members {
		out[i] = *memberToAPI(&members[i])
	}

	return out, nil
}

func (h *Handler) CreateMember(ctx context.Context, req *api.CreateMemberRequest) (*api.Member, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	m, err := h.members.Create(req.Name, req.Email, req.Password, string(req.Role.Or(api.RoleMEMBER)))
	if err != nil {
		return nil, err
	}

	return memberToAPI(m), nil
}

func (h *Handler) GetMember(ctx context.Context, params api.GetMemberParams) (*api.Member, error) {
	if err := requireSelfOrLibrarian(ctx, params.MemberId); err != nil {
		return nil, err
	}

	m, err := h.members.Get(params.MemberId)
	if err != nil {
		return nil, err
	}

	return memberToAPI(m), nil
}

func (h *Handler) UpdateMember(ctx context.Context, req *api.UpdateMemberRequest, params api.UpdateMemberParams) (*api.Member, error) {
	if err := requireSelfOrLibrarian(ctx, params.MemberId); err != nil {
		return nil, err
	}
	if auth.FromContext(ctx).Role != auth.RoleLibrarian && (req.Role.Set || req.Status.Set) {
		return nil, fmt.Errorf("%w: only a librarian can change role or status", service.ErrForbidden)
	}

	m, err := h.members.Update(params.MemberId, service.UpdateInput{
		Name:   req.Name,
		Email:  req.Email,
		Role:   string(req.Role.Or("")),
		Status: string(req.Status.Or("")),
	})
	if err != nil {
		return nil, err
	}

	return memberToAPI(m), nil
}

func (h *Handler) ChangePassword(ctx context.Context, req *api.ChangePasswordRequest, params api.ChangePasswordParams) error {
	if err := requireSelfOrLibrarian(ctx, params.MemberId); err != nil {
		return err
	}

	return h.members.ChangePassword(params.MemberId, req.CurrentPassword, req.NewPassword)
}

func (h *Handler) DeleteMember(ctx context.Context, params api.DeleteMemberParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.members.Delete(params.MemberId)
}

func (h *Handler) DeleteMembers(ctx context.Context, params api.DeleteMembersParams) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.members.DeleteByStatus(string(params.Status))
}

func memberToAPI(m *model.Member) *api.Member {
	return &api.Member{
		ID:        m.ID,
		Name:      m.Name,
		Email:     m.Email,
		Role:      api.Role(m.Role),
		Status:    api.MemberStatus(m.Status),
		CreatedAt: m.CreatedAt,
	}
}
