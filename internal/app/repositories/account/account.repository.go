package accountrepository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"justcallmesu.com/arta/internal/app/models"
	"justcallmesu.com/arta/internal/common/apperror"
	"justcallmesu.com/arta/internal/common/types"
	"justcallmesu.com/arta/internal/database"
)

type Repository struct {
	database *gorm.DB
}

func NewRepository(database *gorm.DB) *Repository {
	return &Repository{
		database: database,
	}
}

func (repository *Repository) CreateWallet(ctx context.Context, userID types.UUID) (*models.Account, error) {
	account := models.Account{
		Name:      "Wallet",
		OwnerType: models.AccountOwnerTypeUser,
		UserID:    &userID,
	}

	err := database.Connection(ctx, repository.database).Transaction(func(transaction *gorm.DB) error {
		return transaction.Create(&account).Error
	})

	if err != nil {
		return nil, repository.handleDatabaseError(err)
	}

	return &account, nil
}

func (repository *Repository) handleDatabaseError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperror.Conflict("Account already exists")
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Account not found")
	default:
		return apperror.Internal(err)
	}
}
