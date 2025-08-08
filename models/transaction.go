package models

import "time"

type Transaction struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Type       string    `json:"type"` // transfer, deposit, withdrawal
	Amount     float64   `json:"amount"`
	FromUserID *uint     `json:"from_user_id"` // bisa null untuk deposit
	ToUserID   *uint     `json:"to_user_id"`   // bisa null untuk withdrawal
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"-"`
}

type TransactionWithUser struct {
	ID            uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	FromUserID    *uint     `json:"from_user_id"`
	FromUserName  string    `json:"from_user_name"`
	FromUserEmail string    `json:"from_user_email"`
	ToUserID      *uint     `json:"to_user_id"`
	ToUserName    string    `json:"to_user_name"`
	ToUserEmail   string    `json:"to_user_email"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"-"`
}
