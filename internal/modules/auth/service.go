package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"recruitment-erp-api/internal/gen/query"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user is inactive")
)

type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
	User        UserProfile
}

type Service struct {
	q  *query.Query
	tm *TokenManager
}

func NewService(q *query.Query, tm *TokenManager) *Service {
	return &Service{q: q, tm: tm}
}

func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	u := s.q.User
	user, err := u.WithContext(ctx).
		Where(u.Email.Lower().Eq(strings.ToLower(strings.TrimSpace(email)))).
		First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	if !user.IsActive {
		return LoginResult{}, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}

	profile, err := s.buildProfile(ctx, user.ID, user.RoleID, user.FullName, user.Email)
	if err != nil {
		return LoginResult{}, err
	}

	token, expiresAt, err := s.tm.Generate(profile.ID, profile.RoleCode, profile.Permissions)
	if err != nil {
		return LoginResult{}, err
	}

	_, _ = u.WithContext(ctx).
		Where(u.ID.Eq(user.ID)).
		UpdateSimple(u.LastLoginAt.Value(time.Now()))

	return LoginResult{
		AccessToken: token,
		ExpiresAt:   expiresAt,
		User:        profile,
	}, nil
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (UserProfile, error) {
	u := s.q.User
	user, err := u.WithContext(ctx).Where(u.ID.Eq(userID)).First()
	if err != nil {
		return UserProfile{}, err
	}
	return s.buildProfile(ctx, user.ID, user.RoleID, user.FullName, user.Email)
}

func (s *Service) buildProfile(ctx context.Context, userID, roleID uuid.UUID, fullName, email string) (UserProfile, error) {
	r := s.q.Role
	role, err := r.WithContext(ctx).Where(r.ID.Eq(roleID)).First()
	if err != nil {
		return UserProfile{}, err
	}

	p := s.q.Permission
	rp := s.q.RolePermission
	permRows, err := p.WithContext(ctx).
		Join(rp, rp.PermissionID.EqCol(p.ID)).
		Where(rp.RoleID.Eq(roleID)).
		Find()
	if err != nil {
		return UserProfile{}, err
	}

	perms := make([]string, 0, len(permRows))
	for _, row := range permRows {
		perms = append(perms, row.Code)
	}

	return UserProfile{
		ID:          userID,
		FullName:    fullName,
		Email:       email,
		RoleCode:    role.Code,
		Permissions: perms,
	}, nil
}
