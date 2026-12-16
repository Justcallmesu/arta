package seeds

import (
	"fmt"

	"github.com/charmbracelet/log"
	"gorm.io/gorm"
	"justcallmesu.com/arta/internal/app/models"
)

var Accounts = []models.Account{
	{
		Name:      string(models.SystemAccountNameMidtrans),
		OwnerType: models.AccountOwnerTypeSystem,
	},
}

func AccountsSeeder(database *gorm.DB, logger *log.Logger) error {
	logger.Info("Running Account Seeders...")

	transactionError := database.Transaction(func(tx *gorm.DB) error {
		for _, account := range Accounts {
			if err := tx.Where("name = ? AND owner_type = ?", account.Name, account.OwnerType).FirstOrCreate(&account).Error; err != nil {
				return fmt.Errorf("seeding accounts %s: %w", account.Name, err)
			}
		}
		return nil
	})

	if transactionError != nil {
		return fmt.Errorf("seeding accounts: %w", transactionError)
	}

	logger.Info("Account Seeders completed successfully")

	return nil
}
