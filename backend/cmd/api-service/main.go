package main

import (
	"encoding/json"
	"log"
	"net/http"

	"backend/internal/database"
	"backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	db := database.ConnectDB()

	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.POST("/tasks", func(c *gin.Context) {
		var task models.Task
		if err := c.ShouldBindJSON(&task); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			// 1. Create the task
			if err := tx.Create(&task).Error; err != nil {
				return err
			}

			// 2. Prepare outbox payload
			payload, _ := json.Marshal(task)

			// 3. Create Outbox event
			event := models.OutboxEvent{
				ID:        uuid.New().String(),
				EventType: "TaskCreated",
				Payload:   string(payload),
			}

			if err := tx.Create(&event).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task and outbox event"})
			return
		}

		c.JSON(http.StatusCreated, task)
	})

	log.Println("API Service running on :8085")
	r.Run(":8085")
}
