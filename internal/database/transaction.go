package database

import (
	"context"

	"gorm.io/gorm"
)

type TransactionManager struct {
	database *gorm.DB
}

type transactionKey struct{}

func NewTransactionManager(database *gorm.DB) *TransactionManager {
	return &TransactionManager{
		database: database,
	}
}

func (manager *TransactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return Connection(ctx, manager.database).Transaction(func(transaction *gorm.DB) error {
		return fn(context.WithValue(ctx, transactionKey{}, transaction))
	})
}

func Connection(ctx context.Context, database *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(transactionKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}

	return database.WithContext(ctx)
}
