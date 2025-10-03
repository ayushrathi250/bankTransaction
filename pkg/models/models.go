package models

import (
	"time"
	"github.com/ayushrathi250/bankTransaction/pkg/config"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	config.Connect()
	db = config.DB
	db.AutoMigrate(&Customer{}, &Account{}, &Transaction{})
}

type Customer struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `json:"name"`
	Email string `json:"email" gorm:"unique"`
	Phone string `json:"phone"`
}

type Account struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	CustomerID uint    `json:"customer_id"`
	AccountNo  string  `json:"account_no" gorm:"unique"`
	Balance    float64 `json:"balance"`
}

type Transaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FromAccID uint      `json:"from_account"`
	ToAccID   uint      `json:"to_account"`
	Amount    float64   `json:"amount"`
	Type      string    `json:"type"` // deposit, withdraw, transfer
	CreatedAt time.Time `json:"created_at"`
}
