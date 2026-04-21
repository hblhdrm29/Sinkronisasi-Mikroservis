package models

import (
	"time"
)

// Task represents a dummy data entity
type Task struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// OutboxEvent represents a message to be relayed to RabbitMQ
type OutboxEvent struct {
	ID          string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	EventType   string    `json:"event_type"`
	Payload     string    `json:"payload"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time `json:"created_at"`
}
