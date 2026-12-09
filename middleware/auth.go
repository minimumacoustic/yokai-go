package middleware
  
import (
	"strings"
	"net/http"
    "log"
    "os"
	"github.com/golang-jwt/jwt"
	"github.com/gin-gonic/gin"
    "github.com/lpernett/godotenv"
)

var JwtSecret []byte

func AuthMiddleware() gin.HandlerFunc {

    e := godotenv.Load()
    if e != nil {
        log.Fatal("Error loading .env file")
    }

    secret := os.Getenv("JWT_SECRET")


    JwtSecret = []byte(secret)

    return func(c *gin.Context) {
        // 1. Берем заголовок Authorization
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
            c.Abort() // Останавливаем запрос здесь
            return
        }

        // 2. Ожидаем формат "Bearer <token>"
        tokenString := strings.TrimPrefix(authHeader, "Bearer ") // нужен пробел после

        // 3. Парсим и валидируем токен
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return JwtSecret, nil // Тот самый секрет из функции login
        })

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        // 4. Достаем ID пользователя из токена и сохраняем в контекст Gin
        claims, _ := token.Claims.(jwt.MapClaims)
        c.Set("userID", claims["sub"]) 

        c.Next() // Идем дальше к основной функции (например, CreateSpirit)
    }
}