package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

var upgrader = websocket.Upgrader{
 ReadBufferSize:  1024,
 WriteBufferSize: 1024,
 CheckOrigin: func(r *http.Request) bool {
        origin := r.Header.Get("Origin")
        return origin == "http://localhost:5173" 
 },
}

func getAll(c *gin.Context) {
  conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
  if err != nil {
   log.Printf("Upgrade error: %v", err)
   return
  }
   defer conn.Close()
  for {
    var yokaiList []Mononoke 
    result := db.Order("id ASC").Find(&yokaiList)

    if result.Error != nil {
      conn.WriteJSON(gin.H{"error": "Database error"})
      break
    }

    err := conn.WriteJSON(gin.H{
        "data": yokaiList,
    })
        
    if err != nil {
        log.Printf("Client disconnected: %v", err)
        break 
    }


    time.Sleep(time.Second)
  } 
}

func catch(c *gin.Context) {
    id := c.Param("id")
    
    var yokai Mononoke
    
    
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
    AllowMethods: []string{"PUT"},
    AllowHeaders: []string{"Content-Type"},
  }))

  router.GET("ws://localhost:5173/api/get_all", getAll)
  router.PUT("/api/catch/:id", catch)
  router.Run(":8080")
} 



