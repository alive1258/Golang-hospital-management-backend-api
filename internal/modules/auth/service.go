package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"hospital-management-api/config"
	"hospital-management-api/internal/middleware"
	apperrors "hospital-management-api/internal/shared/errors"
)

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Register(req RegisterRequest) (*User, error) {
	existing, err := s.repo.FindUserByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.ErrConflict
	}

	role, err := s.repo.FindRoleByName(req.Role)
	if err != nil {
		return nil, err
	}
	if role == nil {
		role = &Role{Name: req.Role, Description: req.Role}
		if err := s.repo.CreateRole(role); err != nil {
			return nil, err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		Email:        req.Email,
		PasswordHash: string(hash),
		FullName:     req.FullName,
		Phone:        req.Phone,
		RoleID:       role.ID,
		IsActive:     true,
	}
	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}
	user.Role = role
	return user, nil
}

func (s *Service) Login(req LoginRequest) (*AuthResponse, error) {
	user, err := s.repo.FindUserByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, apperrors.New("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperrors.New("INVALID_CREDENTIALS", "Invalid email or password", 401)
	}

	access, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}
	refresh, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func (s *Service) generateAccessToken(user *User) (string, error) {
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	claims := middleware.Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   roleName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.JWTAccessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Service) generateRefreshToken(user *User) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	rt := &RefreshToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.cfg.JWTRefreshExpiry),
	}
	if err := s.repo.CreateRefreshToken(rt); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Refresh(token string) (*AuthResponse, error) {
	rt, err := s.repo.FindRefreshToken(token)
	if err != nil {
		return nil, err
	}
	if rt == nil || rt.Revoked || rt.ExpiresAt.Before(time.Now()) {
		return nil, apperrors.ErrUnauthorized
	}

	user, err := s.repo.FindUserByID(rt.UserID)
	if err != nil || user == nil || !user.IsActive {
		return nil, apperrors.ErrUnauthorized
	}

	if err := s.repo.RevokeRefreshToken(token); err != nil {
		return nil, err
	}

	access, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}
	newRefresh, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{AccessToken: access, RefreshToken: newRefresh, User: user}, nil
}

func (s *Service) Logout(token string) error {
	return s.repo.RevokeRefreshToken(token)
}

func (s *Service) ForgotPassword(email string) (string, error) {
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", err
	}
	if user == nil {
		// Do not reveal existence.
		return "", nil
	}
	// In production, send this token via email. Returned here for demo purposes.
	return randomToken()
}

func (s *Service) ResetPassword(token, newPassword string) error {
	// Simplified: token validation would be stored in Redis/DB in production.
	if token == "" {
		return apperrors.ErrBadRequest
	}
	return errors.New("reset password token verification not implemented in demo")
}

func (s *Service) Me(userID uuid.UUID) (*User, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperrors.ErrNotFound
	}
	return user, nil
}