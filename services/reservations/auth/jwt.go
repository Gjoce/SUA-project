package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

const (
	RoleMember    = "MEMBER"
	RoleLibrarian = "LIBRARIAN"
)

var (
	ErrInvalidToken = errors.New("invalid or missing token")
	ErrExpired      = jwt.ErrTokenExpired
	ErrForbidden    = errors.New("access forbidden")
)

type Claims struct {
	MemberID int64
	Name     string
	Role     string
	token    string
}

type tokenClaims struct {
	Name string `json:"name"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type claimsKey struct{}

func Parse(secret []byte, token string) (Claims, error) {
	var tc tokenClaims
	_, err := jwt.ParseWithClaims(token, &tc, func(*jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return Claims{}, errors.Join(ErrInvalidToken, err)
	}
	id, err := strconv.ParseInt(tc.Subject, 10, 64)
	if err != nil || id < 1 || (tc.Role != RoleMember && tc.Role != RoleLibrarian) {
		return Claims{}, ErrInvalidToken
	}
	return Claims{MemberID: id, Name: tc.Name, Role: tc.Role, token: token}, nil
}

func WithClaims(ctx context.Context, claims Claims) context.Context {
	return context.WithValue(ctx, claimsKey{}, claims)
}

func FromContext(ctx context.Context) Claims {
	claims, _ := ctx.Value(claimsKey{}).(Claims)
	return claims
}

func ForwardUser(req *http.Request) {
	if token := FromContext(req.Context()).token; token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func RequireMember(ctx context.Context, id int64) error {
	claims := FromContext(ctx)
	if claims.Role == RoleLibrarian || (id > 0 && claims.MemberID == id) {
		return nil
	}
	return ErrForbidden
}

func MemberFilter(ctx context.Context, requested int64) (int64, error) {
	claims := FromContext(ctx)
	if claims.Role == RoleLibrarian {
		return requested, nil
	}
	if claims.MemberID == 0 || (requested != 0 && claims.MemberID != requested) {
		return 0, ErrForbidden
	}
	return claims.MemberID, nil
}
