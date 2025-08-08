package handlers

import (
	"errors"
	"kc-test/models"
	"kc-test/pkg/utils"
	"kc-test/repositories"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type handlerTransaction struct {
	TransactionRepository repositories.TransactionRepository
	UserRepository        repositories.UserRepository
}

func HandlerTransaction(transactionRepo repositories.TransactionRepository, userRepo repositories.UserRepository) *handlerTransaction {
	return &handlerTransaction{
		TransactionRepository: transactionRepo,
		UserRepository:        userRepo,
	}
}

func (h *handlerTransaction) GetTransactions(c echo.Context) error {
	typeParam := c.QueryParam("type")
	userIDParam := c.QueryParam("user_id")
	limitParam := c.QueryParam("limit")
	pageParam := c.QueryParam("page")
	sortBy := c.QueryParam("sort_by")

	limit, _ := strconv.Atoi(limitParam)
	page, _ := strconv.Atoi(pageParam)
	offset := (page - 1) * limit

	userID, _ := strconv.Atoi(userIDParam)

	transactions, err := h.TransactionRepository.GetTransactions(repositories.TransactionFilter{
		UserID: uint(userID),
		Type:   typeParam,
		Limit:  limit,
		Offset: offset,
		SortBy: sortBy,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to fetch transactions"})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": transactions})
}

func (h *handlerTransaction) GetTransaction(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Invalid ID",
		})
	}

	transaction, err := h.TransactionRepository.GetTransactionByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Transaction not found"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, transaction)
}

func (h *handlerTransaction) Deposit(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	var req struct {
		Amount float64 `json:"amount" validate:"required,gte=50000"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request"})
	}
	if err := c.Validate(&req); err != nil {
		return utils.HandleValidationError(err, c)
	}

	userLogin.Balance += req.Amount
	_, err := h.UserRepository.UpdateUser(*userLogin)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Failed to update user balance after deposit",
		})
	}

	transaction := models.Transaction{
		Type:     "deposit",
		Amount:   req.Amount,
		ToUserID: &userLogin.ID,
	}
	tx, err := h.TransactionRepository.CreateTransaction(transaction)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to save transaction"})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Deposit successful",
		"data":    tx,
	})
}

func (h *handlerTransaction) Withdraw(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	var req struct {
		Amount float64 `json:"amount" validate:"required,gte=50000"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request"})
	}
	if err := c.Validate(&req); err != nil {
		return utils.HandleValidationError(err, c)
	}

	if userLogin.Balance < req.Amount {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Saldo tidak mencukupi"})
	}

	userLogin.Balance -= req.Amount
	_, err := h.UserRepository.UpdateUser(*userLogin)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Failed to update user balance after withdraw",
		})
	}

	transaction := models.Transaction{
		Type:       "withdrawal",
		Amount:     req.Amount,
		FromUserID: &userLogin.ID,
	}
	tx, err := h.TransactionRepository.CreateTransaction(transaction)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to save transaction"})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Withdrawal successful",
		"data":    tx,
	})
}

func (h *handlerTransaction) Transfer(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	var req struct {
		Amount   float64 `json:"amount" validate:"required,gt=0"`
		ToUserID uint    `json:"to_user_id" validate:"required"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request"})
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if userLogin.ID == req.ToUserID {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Cannot transfer to yourself"})
	}
	if userLogin.Balance < req.Amount {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Insufficient balance"})
	}

	toUser, err := h.UserRepository.GetUser(req.ToUserID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Recipient user not found"})
	}

	// update balances
	userLogin.Balance -= req.Amount
	toUser.Balance += req.Amount

	_, err = h.UserRepository.UpdateUser(*userLogin)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Failed to update sender balance after transfer",
		})
	}

	_, err = h.UserRepository.UpdateUser(toUser)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Failed to update recipient balance after transfer",
		})
	}

	transaction := models.Transaction{
		Type:       "transfer",
		Amount:     req.Amount,
		FromUserID: &userLogin.ID,
		ToUserID:   &toUser.ID,
	}
	tx, err := h.TransactionRepository.CreateTransaction(transaction)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to save transaction"})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Transfer successful",
		"data":    tx,
	})
}
