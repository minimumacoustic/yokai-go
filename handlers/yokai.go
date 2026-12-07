package handlers

import (
	"github.com/gin-gonic/gin"
	"math/rand/v2"
	"github.com/google/uuid"
	"log"
	"gobackend/models"
	"errors"
)

func partialUpdateUI(uuidValue uuid.UUID) (models.Mononoke, error) {
    var yokai models.Mononoke

     result := models.DB.Where("id = ?", uuidValue).First(&yokai);
     if result.Error != nil {
        // c.JSON(404, gin.H{"error": "Yokai not found"})
        // return panic("Yokai not found")
        log.Printf("Yokai not found")
        return models.Mononoke{}, errors.New("Yokai not found")
    }
        yokai.Status = !yokai.Status
    models.DB.Save(&yokai)
    // push update message
     return yokai, nil;

}

func Catch(c *gin.Context) {
    id := c.Param("id") 
    num := rand.Uint32N(100)
    if  num > 29 {
       uuidValue, err := uuid.Parse(id)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid UUID format"})
        return
    }

    result, err2 := partialUpdateUI(uuidValue)
    if err2 != nil {
        c.JSON(400, gin.H{"error": "Yokai not found"})
        return
    }

    Broadcast()
    
    c.JSON(200, gin.H{
        "message": "Yokai caught!",
        "data": result,
    })
    } else {
      c.JSON(500, gin.H{"error": "Internal Server Error"})
    }
   
}

func GetAll(c *gin.Context) {
  var yokaiList []models.Mononoke 
  result := models.DB.Order("id ASC").Find(&yokaiList)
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