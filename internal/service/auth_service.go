package service

import (
	"context"
	"ktrkumarbablu/keycloakauthservice/internal/model"
	"ktrkumarbablu/keycloakauthservice/internal/repository"

	"github.com/Nerzal/gocloak/v13"
)

type AuthService interface {
	Login(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error)
	GetToken(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error)
	VerifyToken(ctx context.Context, accessToken string) (*gocloak.IntroSpectTokenResult, error)
	CreateUser(ctx context.Context, req model.CreateUserRequest) (string, error)
	GetUserByID(ctx context.Context, userId string) (*gocloak.User, error)
	CreateRole(ctx context.Context, req model.CreateRoleRequest) (string, error)
	GetRoleByName(ctx context.Context, roleName string) (*gocloak.Role, error)
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	repo repository.AuthRepository
}

func NewAuthService(repo repository.AuthRepository) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Login(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error) {
	jwt, err := s.repo.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	return s.toTokenResponse(jwt), nil
}

func (s *authService) GetToken(ctx context.Context, req model.LoginRequest) (*model.TokenResponse, error) {
	jwt, err := s.repo.GetToken(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	return s.toTokenResponse(jwt), nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error) {
	jwt, err := s.repo.RefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	return s.toTokenResponse(jwt), nil
}

func (s *authService) VerifyToken(ctx context.Context, accessToken string) (*gocloak.IntroSpectTokenResult, error) {
	return s.repo.RetrospectToken(ctx, accessToken)
}

func (s *authService) CreateUser(ctx context.Context, req model.CreateUserRequest) (string, error) {
	return s.repo.CreateUser(ctx, req)
}

func (s *authService) GetUserByID(ctx context.Context, userId string) (*gocloak.User, error) {
	return s.repo.GetUserByID(ctx, userId)
}

func (s *authService) CreateRole(ctx context.Context, req model.CreateRoleRequest) (string, error) {
	return s.repo.CreateRole(ctx, req)
}

func (s *authService) GetRoleByName(ctx context.Context, roleName string) (*gocloak.Role, error) {
	return s.repo.GetRoleByName(ctx, roleName)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.Logout(ctx, refreshToken)
}

func (s *authService) toTokenResponse(jwt *gocloak.JWT) *model.TokenResponse {
	return &model.TokenResponse{
		AccessToken:  jwt.AccessToken,
		RefreshToken: jwt.RefreshToken,
		ExpiresIn:    jwt.ExpiresIn,
	}
}
