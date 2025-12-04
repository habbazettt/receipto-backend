package services

import (
	"errors"
	"strings"
	"time"

	"github.com/habbazettt/receipto-backend/internal/consts"
	"github.com/habbazettt/receipto-backend/internal/models"
	"github.com/habbazettt/receipto-backend/internal/repositories"
	"github.com/habbazettt/receipto-backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repositories.UserRepository
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(email, password, name string) (*models.User, consts.APIStatus, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, consts.StatusBadRequest, errors.New("invalid email")
	}
	if len(password) < 8 {
		return nil, consts.StatusBadRequest, errors.New("password must be at least 8 characters")
	}

	existing, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	if existing != nil {
		return nil, consts.StatusUserAlreadyExists, errors.New("user already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	hashStr := string(hashed)

	user := &models.User{
		Email:        email,
		PasswordHash: &hashStr,
		Name:         &name,
		Provider:     ptrString("local"),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, consts.StatusInternalServerError, err
	}

	user.PasswordHash = nil
	return user, consts.StatusOK, nil
}

func (s *AuthService) Login(email, password string, jwtSecret string) (token string, user *models.User, apiCode consts.APIStatus, err error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return "", nil, consts.StatusBadRequest, errors.New("invalid email")
	}
	if password == "" {
		return "", nil, consts.StatusBadRequest, errors.New("password is required")
	}

	u, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, consts.StatusInternalServerError, err
	}
	if u == nil {
		return "", nil, consts.StatusUnauthorized, errors.New("invalid credentials")
	}
	if u.PasswordHash == nil {
		return "", nil, consts.StatusUnauthorized, errors.New("invalid credentials")
	}

	// compare
	if err := bcrypt.CompareHashAndPassword([]byte(*u.PasswordHash), []byte(password)); err != nil {
		return "", nil, consts.StatusUnauthorized, errors.New("invalid credentials")
	}

	// generate token (sub as user.ID string, role default "user" for now)
	tok, err := utils.GenerateToken(jwtSecret, u.ID, "user", 24*time.Hour)
	if err != nil {
		return "", nil, consts.StatusInternalServerError, err
	}

	// hide password
	u.PasswordHash = nil
	return tok, u, consts.StatusOK, nil
}

func (s *AuthService) ProvisionOAuthUser(provider string, providerID string, email string, name string) (*models.User, consts.APIStatus, error) {
	// try find by provider
	u, err := s.userRepo.FindByProvider(provider, providerID)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	if u != nil {
		// update email/name if changed
		changed := false
		if u.Email != email {
			u.Email = email
			changed = true
		}
		if name != "" && (u.Name == nil || *u.Name != name) {
			u.Name = &name
			changed = true
		}
		if changed {
			if err := s.userRepo.Update(u); err != nil {
				return nil, consts.StatusInternalServerError, err
			}
		}
		u.PasswordHash = nil
		return u, consts.StatusOK, nil
	}

	// try find by email (link account)
	existingByEmail, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	if existingByEmail != nil {
		// link provider info to existing account
		existingByEmail.Provider = ptrString(provider)
		existingByEmail.ProviderID = ptrString(providerID)
		if existingByEmail.Name == nil && name != "" {
			existingByEmail.Name = &name
		}
		if err := s.userRepo.Update(existingByEmail); err != nil {
			return nil, consts.StatusInternalServerError, err
		}
		existingByEmail.PasswordHash = nil
		return existingByEmail, consts.StatusOK, nil
	}

	// create new user
	user := &models.User{
		Email:      email,
		Name:       &name,
		Provider:   ptrString(provider),
		ProviderID: ptrString(providerID),
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	user.PasswordHash = nil
	return user, consts.StatusOK, nil
}

func ptrString(s string) *string { return &s }