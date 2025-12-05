package repositories

import (
	"errors"

	"github.com/habbazettt/receipto-backend/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Create(u *models.User) error {
	return r.db.Create(u).Error
}

func (r *UserRepository) FindByProvider(provider string, providerID string) (*models.User, error) {
	var u models.User
	if err := r.db.Where("provider = ? AND provider_id = ?", provider, providerID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Update(u *models.User) error {
	return r.db.Save(u).Error
}

// FindOAuthAccount finds OAuthAccount by provider + providerID
func (r *UserRepository) FindOAuthAccount(provider, providerID string) (*models.OAuthAccount, error) {
	var oa models.OAuthAccount
	if err := r.db.Where("provider = ? AND provider_id = ?", provider, providerID).First(&oa).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &oa, nil
}

func (r *UserRepository) CreateOAuthAccount(oa *models.OAuthAccount) error {
	return r.db.Create(oa).Error
}

func (r *UserRepository) FindUserByID(id string) (*models.User, error) {
	var u models.User
	if err := r.db.Preload("OAuthAccounts").Where("id = ?", id).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) ListOAuthAccountsByUser(userID string) ([]models.OAuthAccount, error) {
	var list []models.OAuthAccount
	if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *UserRepository) DeleteOAuthAccountByID(id string) error {
	return r.db.Delete(&models.OAuthAccount{}, "id = ?", id).Error
}
