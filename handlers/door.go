package handlers

import (
	"github.com/gin-gonic/gin"
	"pintu-api/config"
	"pintu-api/models"
)

// GET /door -> Ambil semua data pintu
func GetDoorStatus(c *gin.Context) {
	var doors []models.Door
	if err := config.DB.Find(&doors).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal ambil data"})
		return
	}

	c.JSON(200, doors)
}

// POST /door/:id -> Update status pintu
func UpdateDoorStatus(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Status string `json:"status"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "JSON tidak valid"})
		return
	}

	var door models.Door
	if err := config.DB.First(&door, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Pintu tidak ditemukan"})
		return
	}

	door.Status = body.Status
	config.DB.Save(&door)

	c.JSON(200, gin.H{
		"message": "Status berhasil diperbarui",
		"data":    door,
	})
}

func CreateDoor(c *gin.Context) {
	var body struct {
		Pintu string `json:"pintu"`
		Status string `json:"status"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "JSON tidak valid"})
		return
	}
	door := models.Door{
		Pintu:  body.Pintu,
		Status: body.Status,
	}
	if err := config.DB.Create(&door).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal membuat pintu"})
		return
	}

	c.JSON(201, gin.H{
		"message": "Pintu berhasil dibuat",
		"data":    door,
	})
}

func DeleteDoor(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.Door{}, id).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal menghapus pintu"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Pintu berhasil dihapus",
	})
}
