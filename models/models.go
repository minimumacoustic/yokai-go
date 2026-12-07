package models

import (
	"github.com/google/uuid"
  "gorm.io/gorm"
  "gorm.io/driver/postgres"
)


var DB *gorm.DB

type Mononoke struct {
  ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()" json:"id"`
  Name  string `json:"name"`
  Level string `json:"level"`
  Location string `json:"location"`
  Status bool `json:"status"`
}

type User struct {
  ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()" json:"id"`
  Name string `json:"name" gorm:"unique;not null"`
  PasswordHash string `json:"-"`
}

func InitDB() {
  dsn := "host=localhost user=pashtet password=1488 dbname=go_db port=5432"
  var err error
  DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
  if err != nil {
    panic("failed to connect database")
  }

  err = DB.AutoMigrate(&User{})
  if err != nil {
    panic("failed to migrate database")
  }
}

