package repositories

import (
	"kc-test/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	CreateTransaction(transaction models.Transaction) (models.Transaction, error)
	GetTransactions(filter TransactionFilter) ([]models.Transaction, error)
	GetTransactionByID(id uint) (models.TransactionWithUser, error)
}

func RepositoryTransaction(db *gorm.DB) *repository {
	return &repository{db}
}

type TransactionFilter struct {
	UserID uint
	Type   string
	Limit  int
	Offset int
	SortBy string // e.g. "created_at desc"
}

func (r *repository) GetTransactions(filter TransactionFilter) ([]models.Transaction, error) {
	var transactions []models.Transaction
	query := r.db.Model(&models.Transaction{})

	if filter.UserID != 0 {
		query = query.Where("from_user_id = ? OR to_user_id = ?", filter.UserID, filter.UserID)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.SortBy != "" {
		query = query.Order(filter.SortBy)
	} else {
		query = query.Order("created_at desc")
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&transactions).Error
	return transactions, err
}

func (r *repository) GetTransactionByID(id uint) (models.TransactionWithUser, error) {
	var transaction models.TransactionWithUser

	query := r.db.Table("transactions").
		Select(`
			transactions.id,
			transactions.amount,
			transactions.type,
			transactions.created_at,
			from_user.id AS from_user_id,
			from_user.name AS from_user_name,
			from_user.email AS from_user_email,
			to_user.id AS to_user_id,
			to_user.name AS to_user_name,
			to_user.email AS to_user_email
		`).
		Joins("LEFT JOIN users AS from_user ON transactions.from_user_id = from_user.id").
		Joins("LEFT JOIN users AS to_user ON transactions.to_user_id = to_user.id").
		Where("transactions.id = ?", id).
		Scan(&transaction)

	if query.Error != nil {
		return models.TransactionWithUser{}, query.Error
	}

	if query.RowsAffected == 0 {
		return models.TransactionWithUser{}, gorm.ErrRecordNotFound
	}

	return transaction, nil
}

func (r *repository) CreateTransaction(transaction models.Transaction) (models.Transaction, error) {
	err := r.db.Create(&transaction).Error
	return transaction, err
}
