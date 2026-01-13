package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Mononoke struct {
  gorm.Model
  Name  string
  Level string
  Location string
  Status bool
}

var db *gorm.DB

func initDB() {
  dsn := "host=localhost user=pashtet password=1488 dbname=go_db port=5432"
  db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
  if err != nil {
    panic("failed to connect database")
  }

  // Migrate the schema
  db.AutoMigrate(&Mononoke{})

}

func getAll(c *gin.Context) {
  var yokaiList []Mononoke 
  result := db.Find(&yokaiList)
  if result.Error != nil {
     c.JSON(500, gin.H { 
      "error": "Failed to fetch yokai list",
      "details": result.Error.Error(),})
  }
  c.JSON(200, gin.H{
        "data": yokaiList,
    })
}

func catch(c *gin.Context) {
    id := c.Param("id")
    
    var yokai Mononoke
    
    // Поиск и обновление в одном запросе
    result := db.First(&yokai, id)
    if result.Error != nil {
        c.JSON(404, gin.H{"error": "Yokai not found"})
        return
    }
    
    // Обновляем статус
    yokai.Status = true
    db.Save(&yokai)
    
    c.JSON(200, gin.H{
        "message": "Yokai caught!",
        "data": yokai,
    })
}


func main() {
  initDB()

  router := gin.Default()

  router.GET("api/get_all", getAll)
  router.PUT("api/catch/:id", catch)
  router.Run(":8080")
} 



