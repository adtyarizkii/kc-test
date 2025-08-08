package handlers

import (
	"fmt"
	authdto "kc-test/dto/auth"
	"kc-test/models"
	jwtToken "kc-test/pkg/jwt"
	"kc-test/pkg/mysql"
	"kc-test/pkg/utils"
	"kc-test/repositories"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type handlerAuth struct {
	AuthRepository repositories.AuthRepository
}

func HandlerAuth(AuthRepository repositories.AuthRepository) *handlerAuth {
	return &handlerAuth{AuthRepository}
}

func (h *handlerAuth) Register(c echo.Context) error {
	var req authdto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request format"})
	}

	if err := c.Validate(&req); err != nil {
		return utils.HandleValidationError(err, c)
	}

	var existingUser models.User
	if err := mysql.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Email sudah terdaftar"})
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Balance:  req.Balance,
		Role:     "user",
	}

	if err := mysql.DB.Create(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to register user"})
	}

	return c.JSON(http.StatusOK, authdto.RegisterResponse{
		Name:    user.Name,
		Email:   user.Email,
		Balance: user.Balance,
	})
}

func (h *handlerAuth) Login(c echo.Context) error {
	var req authdto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid request"})
	}

	var user models.User
	if err := mysql.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Email tidak ditemukan"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Password salah"})
	}

	//generate token
	claims := jwt.MapClaims{}
	claims["id"] = user.ID
	claims["email"] = user.Email
	claims["role"] = user.Role
	claims["exp"] = time.Now().Add(time.Hour * 2).Unix() // 2 hours expired

	token, errGenerateToken := jwtToken.GenerateToken(&claims)
	if errGenerateToken != nil {
		log.Println(errGenerateToken)
		fmt.Println("Unauthorize")
		return errGenerateToken
	}

	return c.JSON(http.StatusOK, authdto.LoginResponse{
		Name:  user.Name,
		Email: user.Email,
		Token: token,
	})
}
