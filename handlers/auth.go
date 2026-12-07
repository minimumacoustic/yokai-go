package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gobackend/models"
    "time"
    "gobackend/middleware"
    "github.com/golang-jwt/jwt"
)

type RegisterInput struct {
    Name    string `json:"name" binding:"required"`
    Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
   var input RegisterInput

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Bad format"})
        return
    }

    hashedPass, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Encryption error"})
        return
    }

    newUser := models.User{
        Name:        input.Name,
        PasswordHash: string(hashedPass),
    }

    result := models.DB.Create(&newUser)
    if result.Error != nil {
        c.JSON(http.StatusConflict, gin.H{"error": "This name is already taken"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Successfully registered", "userId": newUser.ID})
}

func Login(c *gin.Context) {
   var input RegisterInput // Используем ту же структуру для входа

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Bad format"})
        return
    }

    var user models.User
    // 1. Ищем пользователя в БД по имени
    if err := models.DB.Where("name = ?", input.Name).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid name or password"})
        return
    }

    // 2. Сравниваем хеш из БД с введенным паролем
    err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid name or password"})
        return
    }

    // 3. Создаем JWT токен
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "sub": user.ID,                                // Subject (ID пользователя)
        "exp": time.Now().Add(time.Hour * 24).Unix(), // Истекает через 24 часа
    })

    // 4. Подписываем токен нашим секретом
    tokenString, err := token.SignedString(middleware.JwtSecret)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create token"})
        return
    }

    // 5. Отдаем токен фронтенду
    c.JSON(http.StatusOK, gin.H{"token": tokenString})
}