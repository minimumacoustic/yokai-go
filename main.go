package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
  "github.com/gin-contrib/cors"
  "github.com/google/uuid"
  
)



type Mononoke struct {
  ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()" json:"id"`
  Name  string `json:"name"`
  Level string `json:"level"`
  Location string `json:"location"`
  Status bool `json:"status"`
}


var db *gorm.DB

func initDB() {
  dsn := "host=localhost user=pashtet password=1488 dbname=go_db port=5432"
  var err error
  db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
  if err != nil {
    panic("failed to connect database")
  }

  
}



func getAll(c *gin.Context) {
  var yokaiList []Mononoke 
  result := db.Order("id ASC").Find(&yokaiList)
  if result.Error != nil {
     c.JSON(500, gin.H { 
      "error": "Failed to fetch yokai list",
      "details": result.Error.Error(),})
      return
  }
  c.JSON(200, gin.H{
        "data": yokaiList,
    })
}

func catch(c *gin.Context) {
    id := c.Param("id")
    
    var yokai Mononoke
    
    // Поиск и обновление в одном запросе
    uuidValue, err := uuid.Parse(id)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid UUID format"})
        return
    }

     result := db.Where("id = ?", uuidValue).First(&yokai)
    if result.Error != nil {
        c.JSON(404, gin.H{"error": "Yokai not found"})
        return
    }
    
    // Обновляем статус
    yokai.Status = !yokai.Status
    db.Save(&yokai)
    
    c.JSON(200, gin.H{
        "message": "Yokai caught!",
        "data": yokai,
    })
}


func main() {
  initDB()

  router := gin.Default()
  router.Use(cors.New(cors.Config{
    AllowOrigins: []string{"http://localhost:5173"},
    AllowMethods: []string{"GET", "PUT"},
    AllowHeaders: []string{"Content-Type"},
  }))

  router.GET("api/get_all", getAll)
  router.PUT("api/catch/:id", catch)
  router.Run(":8080")
} 



