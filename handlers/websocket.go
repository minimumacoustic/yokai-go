package handlers

import (
	"github.com/gorilla/websocket"
	"sync"
	"net/http"
	"github.com/gin-gonic/gin"
	"log"
  
  
)

// объявляем список активных подключений по сокету
var activeClients = make(map[*websocket.Conn]bool)
var mu sync.Mutex



func Broadcast() {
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

var Upgrader = websocket.Upgrader{
 ReadBufferSize:  1024,
 WriteBufferSize: 1024,
 CheckOrigin: func(r *http.Request) bool {
        origin := r.Header.Get("Origin")
        return origin == "http://localhost:5173" 
 },
}

func HandleWebSocket(c *gin.Context) {
  conn, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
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