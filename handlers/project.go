package handlers

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "project/database"   // 👈 Changed from chirp-api to project
    "project/models"     // 👈 Changed from chirp-api to project
)

type ChirpCreate struct {
    Message string `json:"message" binding:"required,max=255"`
}

// GET /chirps - List all chirps
func GetChirps(c *gin.Context) {
    var chirps []models.Chirp
    database.DB.Preload("User").Order("created_at desc").Limit(50).Find(&chirps)
    c.JSON(http.StatusOK, chirps)
}

// POST /chirps - Create chirp
func CreateChirp(c *gin.Context) {
    var input ChirpCreate
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    chirp := models.Chirp{
        Message: input.Message,
        UserID:  1,
    }

    database.DB.Create(&chirp)
    database.DB.Preload("User").First(&chirp, chirp.ID)
    c.JSON(http.StatusCreated, chirp)
}

// DELETE /chirps/:id - Delete chirp
func DeleteChirp(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
        return
    }

    var chirp models.Chirp
    result := database.DB.Where("id = ? AND user_id = ?", id, 1).First(&chirp)
    if result.Error == gorm.ErrRecordNotFound {
        c.JSON(http.StatusNotFound, gin.H{"error": "Chirp not found"})
        return
    }

    database.DB.Delete(&chirp)
    c.JSON(http.StatusOK, gin.H{"message": "Chirp deleted"})
}
