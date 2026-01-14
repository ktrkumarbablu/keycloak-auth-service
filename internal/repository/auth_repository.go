package repository

import (
	"context"
	"errors"
	"ktrkumarbablu/keycloakauthservice/internal/config"
	"ktrkumarbablu/keycloakauthservice/internal/model"

	"github.com/Nerzal/gocloak/v13"
)

type AuthRepository interface {
	Login(ctx context.Context, username, password string) (*gocloak.JWT, error)
	GetToken(ctx context.Context, username, password string) (*gocloak.JWT, error)
	RefreshToken(ctx context.Context, refreshToken string) (*gocloak.JWT, error)
	RetrospectToken(ctx context.Context, accessToken string) (*gocloak.IntroSpectTokenResult, error)
	CreateUser(ctx context.Context, user model.CreateUserRequest) (string, error)
	GetUserByID(ctx context.Context, userID string) (*gocloak.User, error)
	CreateRole(ctx context.Context, role model.CreateRoleRequest) (string, error)
	GetRoleByName(ctx context.Context, roleName string) (*gocloak.Role, error)
	Logout(ctx context.Context, refreshToken string) error
}

type keycloakRepository struct {
	client *gocloak.GoCloak
	config *config.Config
}

func NewAuthRepository(cfg *config.Config) AuthRepository {
	client := gocloak.NewClient(cfg.KeycloakURL)
	return &keycloakRepository{
		client: client,
		config: cfg,
	}
}

func (r *keycloakRepository) Login(ctx context.Context, username, password string) (*gocloak.JWT, error) {
	token, err := r.client.Login(ctx, r.config.KeycloakClientID, r.config.KeycloakClientSecret, r.config.KeycloakRealm, username, password)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (r *keycloakRepository) GetToken(ctx context.Context, username, password string) (*gocloak.JWT, error) {
	// Included alias for Login if needed, or separate logic
	return r.Login(ctx, username, password)
}

func (r *keycloakRepository) RefreshToken(ctx context.Context, refreshToken string) (*gocloak.JWT, error) {
	token, err := r.client.RefreshToken(ctx, refreshToken, r.config.KeycloakClientID, r.config.KeycloakClientSecret, r.config.KeycloakRealm)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (r *keycloakRepository) RetrospectToken(ctx context.Context, accessToken string) (*gocloak.IntroSpectTokenResult, error) {
	rptResult, err := r.client.RetrospectToken(ctx, accessToken, r.config.KeycloakClientID, r.config.KeycloakClientSecret, r.config.KeycloakRealm)
	if err != nil {
		return nil, err
	}
	return rptResult, nil
}

func (r *keycloakRepository) CreateUser(ctx context.Context, user model.CreateUserRequest) (string, error) {
	// First convert model.CreateUserRequest to gocloak.User
	// Note: Logging in as admin is usually required to create users.
	// For simplicity, we assume the service account or configured admin credentials are used to get a token first.
	// In a production service, you'd manage an admin token.

	adminToken, err := r.client.LoginAdmin(ctx, r.config.KeycloakAdmin, r.config.KeycloakAdminPassword, "master")
	if err != nil {
		return "", errors.New("failed to login as admin: " + err.Error())
	}

	u := gocloak.User{
		Username:      gocloak.StringP(user.Username),
		FirstName:     gocloak.StringP(user.FirstName),
		LastName:      gocloak.StringP(user.LastName),
		Email:         gocloak.StringP(user.Email),
		Enabled:       gocloak.BoolP(true),
		EmailVerified: gocloak.BoolP(true),
	}

	userId, err := r.client.CreateUser(ctx, adminToken.AccessToken, r.config.KeycloakRealm, u)
	if err != nil {
		return "", err
	}

	// Set Password
	err = r.client.SetPassword(ctx, adminToken.AccessToken, userId, r.config.KeycloakRealm, user.Password, false)
	if err != nil {
		// Rollback? Logic depends on requirements. For now, return error.
		return userId, errors.New("user created but password set failed: " + err.Error())
	}

	return userId, nil
}

func (r *keycloakRepository) GetUserByID(ctx context.Context, userID string) (*gocloak.User, error) {
	adminToken, err := r.client.LoginAdmin(ctx, r.config.KeycloakAdmin, r.config.KeycloakAdminPassword, "master")
	if err != nil {
		return nil, err
	}

	return r.client.GetUserByID(ctx, adminToken.AccessToken, r.config.KeycloakRealm, userID)
}

func (r *keycloakRepository) CreateRole(ctx context.Context, role model.CreateRoleRequest) (string, error) {
	adminToken, err := r.client.LoginAdmin(ctx, r.config.KeycloakAdmin, r.config.KeycloakAdminPassword, "master")
	if err != nil {
		return "", err
	}

	rArg := gocloak.Role{
		Name:        gocloak.StringP(role.Name),
		Description: gocloak.StringP(role.Description),
	}

	roleId, err := r.client.CreateRealmRole(ctx, adminToken.AccessToken, r.config.KeycloakRealm, rArg)
	if err != nil {
		return "", err
	}
	return roleId, nil
}

func (r *keycloakRepository) GetRoleByName(ctx context.Context, roleName string) (*gocloak.Role, error) {
	adminToken, err := r.client.LoginAdmin(ctx, r.config.KeycloakAdmin, r.config.KeycloakAdminPassword, "master")
	if err != nil {
		return nil, err
	}

	return r.client.GetRealmRole(ctx, adminToken.AccessToken, r.config.KeycloakRealm, roleName)
}

func (r *keycloakRepository) Logout(ctx context.Context, refreshToken string) error {
	return r.client.Logout(ctx, r.config.KeycloakClientID, r.config.KeycloakClientSecret, r.config.KeycloakRealm, refreshToken)
}
