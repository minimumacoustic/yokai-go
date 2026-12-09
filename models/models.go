package models

import (
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/lpernett/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


var DB *gorm.DB

type Mononoke struct {
  ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"id"`
  Name  string `json:"name"`
  Level string `json:"level"`
  Location string `json:"location"`
  Status bool `json:"status"`
}

type User struct {
  ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"id"`
  Name string `json:"name" gorm:"unique;not null"`
  PasswordHash string `json:"-"`
}

func InitDB() {

  e := godotenv.Load()
  if e != nil {
    log.Fatal("Error loading .env file")
  }

  db_dsn := os.Getenv("DB_DSN")
  dsn := db_dsn

  var err error
  DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
  if err != nil {
    panic("failed to connect database")
  }

  err = DB.AutoMigrate(&User{}, &Mononoke{})
  if err != nil {
    panic("failed to migrate database")
  }
}

