package handlers

import (
	"errors"
	usersdto "kc-test/dto/user"
	"kc-test/models"
	"kc-test/repositories"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type handlerUser struct {
	UserRepository repositories.UserRepository
}

func HandlerUser(UserRepository repositories.UserRepository) *handlerUser {
	return &handlerUser{UserRepository}
}

func (h *handlerUser) FindUsers(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	if userLogin.Role != "admin" {
		return c.JSON(http.StatusForbidden, echo.Map{"error": "Only admin can view all users"})
	}

	users, err := h.UserRepository.FindUsers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, users)
}

func (h *handlerUser) GetUser(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	user, err := h.UserRepository.GetUser(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "user not found"})
	}
	return c.JSON(http.StatusOK, user)
}

func (h *handlerUser) UpdateUser(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Invalid ID",
		})
	}

	if userLogin.Role != "admin" && userLogin.ID != uint(id) {
		return c.JSON(http.StatusForbidden, echo.Map{
			"error": "You are not allowed to update other user data",
		})
	}

	var req usersdto.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request payload"})
	}
	if req.Role != nil {
		if userLogin.Role != "admin" {
			return c.JSON(http.StatusForbidden, echo.Map{
				"error": "You are not allowed to update role",
			})
		}
		if *req.Role != "admin" && *req.Role != "user" {
			return c.JSON(http.StatusBadRequest, echo.Map{
				"error": "Role must be either 'admin' or 'user'",
			})
		}
	}

	user := models.User{}
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Password != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
		}
		user.Password = string(hashedPassword)
	}
	if req.Role != nil {
		user.Role = *req.Role
	}

	user.ID = uint(id)
	updateUser, err := h.UserRepository.UpdateUser(user)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "User updated successfully",
		"data":    updateUser,
	})
}

func (h *handlerUser) DeleteUser(c echo.Context) error {
	userLogin := c.Get("user").(*models.User)

	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Invalid ID",
		})
	}

	if userLogin.Role != "admin" && userLogin.ID != uint(id) {
		return c.JSON(http.StatusForbidden, echo.Map{
			"error": "You are not allowed to delete other users",
		})
	}

	user, err := h.UserRepository.GetUser(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": "User not found",
		})
	}

	data, err := h.UserRepository.DeleteUser(user)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "User deleted successfully",
		"data":    data,
	})
}

func (h *handlerUser) GetBalance(c echo.Context) error {
	user := c.Get("user").(*models.User)

	return c.JSON(http.StatusOK, echo.Map{
		"user_id": user.ID,
		"name":    user.Name,
		"email":   user.Email,
		"balance": user.Balance,
	})
}
