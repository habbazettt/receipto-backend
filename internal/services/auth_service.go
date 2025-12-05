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
	"gorm.io/gorm"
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
	tok, err := utils.GenerateToken(jwtSecret, u.ID, "user", 15*time.Minute)
	if err != nil {
		return "", nil, consts.StatusInternalServerError, err
	}

	// hide password
	u.PasswordHash = nil
	return tok, u, consts.StatusOK, nil
}

func (s *AuthService) ProvisionOAuthUser(provider, providerID, email, name string) (*models.User, consts.APIStatus, error) {
	// 1. check existing oauth account
	oa, err := s.userRepo.FindOAuthAccount(provider, providerID)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	if oa != nil {
		// load associated user
		u, err := s.userRepo.FindUserByID(oa.UserID)
		if err != nil {
			return nil, consts.StatusInternalServerError, err
		}
		if u == nil {
			// inconsistent state; remove oauth account and continue to create a new user
			// or return error; here we return error
			return nil, consts.StatusInternalServerError, errors.New("inconsistent oauth mapping")
		}
		u.PasswordHash = nil
		return u, consts.StatusOK, nil
	}

	// 2. if not found by provider, try find by email
	existing, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	if existing != nil {
		// create oauth account linking to existing user
		newOA := &models.OAuthAccount{
			UserID:     existing.ID,
			Provider:   provider,
			ProviderID: providerID,
		}
		if err := s.userRepo.CreateOAuthAccount(newOA); err != nil {
			return nil, consts.StatusInternalServerError, err
		}
		existing.PasswordHash = nil
		return existing, consts.StatusOK, nil
	}

	// 3. else create new user + oauth account
	user := &models.User{
		Email: email,
		Name:  &name,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	oa = &models.OAuthAccount{
		UserID:     user.ID,
		Provider:   provider,
		ProviderID: providerID,
	}
	if err := s.userRepo.CreateOAuthAccount(oa); err != nil {
		return nil, consts.StatusInternalServerError, err
	}
	user.PasswordHash = nil
	return user, consts.StatusOK, nil
}

// ListOAuthAccounts returns list of OAuthAccounts for a user
func (s *AuthService) ListOAuthAccounts(userID string) ([]models.OAuthAccount, error) {
	return s.userRepo.ListOAuthAccountsByUser(userID)
}

// UnlinkOAuthAccount removes a linked oauth account after verifying ownership.
// returns error if not found or not owned by user.
func (s *AuthService) UnlinkOAuthAccount(userID, oauthID string) error {
	// verify ownership
	accounts, err := s.userRepo.ListOAuthAccountsByUser(userID)
	if err != nil {
		return err
	}
	var found bool
	for _, a := range accounts {
		if a.ID == oauthID {
			found = true
			break
		}
	}
	if !found {
		// not found or not owned
		return gorm.ErrRecordNotFound
	}
	return s.userRepo.DeleteOAuthAccountByID(oauthID)
}

// GetCurrentUser returns user (without password hash) by id
func (s *AuthService) GetCurrentUser(userID string) (*models.User, error) {
	u, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, gorm.ErrRecordNotFound
	}
	u.PasswordHash = nil
	return u, nil
}