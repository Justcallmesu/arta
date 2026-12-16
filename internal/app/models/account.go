package models

import "justcallmesu.com/arta/internal/common/types"

type AccountOwnerType string

const (
	AccountOwnerTypeUser   AccountOwnerType = "user"
	AccountOwnerTypeSystem AccountOwnerType = "system"
)

type SystemAccountName string

const (
	SystemAccountNameMidtrans SystemAccountName = "Midtrans"
)

type Account struct {
	types.BaseModel
	Name      string           `gorm:"not null" json:"name"`
	OwnerType AccountOwnerType `gorm:"not null" json:"ownerType"`
	Balance   int64            `gorm:"not null;default:0" json:"balance"`
	UserID    *types.UUID      `gorm:"index;unique" json:"userId,omitempty"`
	User      *User            `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:RESTRICT" json:"user,omitempty"`
}
