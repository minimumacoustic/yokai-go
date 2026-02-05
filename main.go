package main

import (
	"errors"
	"log"
	"math/rand/v2"
	"net/http"
	"time"
  "sync"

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

// метод модели
func (u *Mononoke) AfterUpdate(db *gorm.DB) (err error) {
      broadcast()
      return nil
}

// объявляем список активных подключений по сокету
var activeClients = make(map[*websocket.Conn]bool)
var mu sync.Mutex

func broadcast() {
  mu.Lock()
  defer mu.Unlock()
  for client := range activeClients {
    err := client.WriteMessage(websocket.TextMessage, []byte("the db has changed"))
    if err != nil {
      client.Close()
      delete(activeClients, client)
    }
  }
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

func changeRandLevel() {
  levels := []string{"red", "yellow", "green"}
  var randomYokai Mononoke
  result := db.Order("RANDOM()").First(&randomYokai)
  if result.Error != nil {
		log.Printf("Ёкаи не найдены: %v", result.Error)
		return
	}
  newStatus := levels[rand.IntN(len(levels))]
  db.Model(&randomYokai).Update("Level", newStatus)
}

var upgrader = websocket.Upgrader{
 ReadBufferSize:  1024,
 WriteBufferSize: 1024,
 CheckOrigin: func(r *http.Request) bool {
        origin := r.Header.Get("Origin")
        return origin == "http://localhost:5173" 
 },
}



func partialUpdateUI(uuidValue uuid.UUID) (Mononoke, error) {
    var yokai Mononoke

     result := db.Where("id = ?", uuidValue).First(&yokai);
     if result.Error != nil {
        // c.JSON(404, gin.H{"error": "Yokai not found"})
        // return panic("Yokai not found")
        log.Printf("Yokai not found")
        return Mononoke{}, errors.New("Yokai not found")
    }
        yokai.Status = !yokai.Status
    db.Save(&yokai)
    // push update message
     return yokai, nil;

}

func catch(c *gin.Context) {
    id := c.Param("id")
    
    
    
    num := rand.Uint32N(100)
    if  num > 29 {
       uuidValue, err := uuid.Parse(id)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid UUID format"})
        return
    }

    //  result := db.Where("id = ?", uuidValue).First(&yokai)
    // if result.Error != nil {
    //     c.JSON(404, gin.H{"error": "Yokai not found"})
    //     return
    // }
    
    
    // yokai.Status = !yokai.Status
    // db.Save(&yokai)
    result, err2 := partialUpdateUI(uuidValue)
    if err2 != nil {
        c.JSON(400, gin.H{"error": "Yokai not found"})
        return
    }
    c.JSON(200, gin.H{
        "message": "Yokai caught!",
        "data": result,
    })
    } else {
      c.JSON(500, gin.H{"error": "Internal Server Error"})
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

func handleWebSocket(c *gin.Context) {
  conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
  if err != nil {
    log.Printf("Upgrade error: %v", err)
    return
  }

  mu.Lock()
  activeClients[conn] = true
  mu.Unlock()

  defer func() {
        mu.Lock()
        delete(activeClients, conn)
        mu.Unlock()
        conn.Close()
    }()

  for {
    _, _, err := conn.ReadMessage()
    if err != nil {
      break
    }
  }
}

func main() {
  initDB()

  ticker := time.NewTicker(2 * time.Minute)
  defer ticker.Stop()

  router := gin.Default()
  router.Use(cors.New(cors.Config{
    AllowOrigins: []string{"http://localhost:5173"},
    AllowMethods: []string{"PUT"},
    AllowHeaders: []string{"Content-Type"},
  }))

  for range ticker.C {
		changeRandLevel()
	}

  router.GET("/api/get_all", getAll)
  router.PUT("/api/catch/:id", catch)
  router.GET("/ws", handleWebSocket)
  router.Run(":8080")
} 



