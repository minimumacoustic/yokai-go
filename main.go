package main

import (
	"gobackend/handlers"
	"gobackend/middleware"
	"gobackend/models"
	"log"
	"math/rand/v2"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	
)



func changeRandLevel() {
  levels := []string{"red", "yellow", "green"}
  var randomYokai models.Mononoke
  result := models.DB.Order("RANDOM()").First(&randomYokai)
  if result.Error != nil {
		log.Printf("Ёкаи не найдены: %v", result.Error)
		return
	}
  newStatus := levels[rand.IntN(len(levels))]
  models.DB.Model(&randomYokai).Update("Level", newStatus)
  handlers.Broadcast()
}

func main() {
  models.InitDB()

  go func() {
      ticker := time.NewTicker(5 * time.Second)
      defer ticker.Stop()
        
      for range ticker.C {
         changeRandLevel()
        }
    }()

  router := gin.Default()
  router.Use(cors.New(cors.Config{
    AllowOrigins: []string{"http://localhost:5173"},
    AllowMethods: []string{"PUT", "GET", "POST"},
    AllowHeaders: []string{"Content-Type", "Authorization"},
  }))

  protected := router.Group("/api")
  protected.Use(middleware.AuthMiddleware())
  {
    protected.GET("/get_all", handlers.GetAll)
    protected.PUT("/catch/:id", handlers.Catch)
  }

  
  router.GET("/ws", handlers.HandleWebSocket)
  router.POST("/register", handlers.Register)
  router.POST("/login", handlers.Login)
  router.Run(":8080")
} 



