package main

import (
	"context"
	"log"
	"time"

	"backend/internal/database"
	"backend/internal/models"
	"backend/internal/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	db := database.ConnectDB()
	conn, ch := rabbitmq.ConnectRabbitMQ()
	defer conn.Close()
	defer ch.Close()

	// Declare queue
	q, err := ch.QueueDeclare(
		"task_events", // name
		true,          // durable
		false,         // delete when unused
		false,         // exclusive
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}

	log.Println("Outbox Worker started. Polling every 5 seconds...")

	for {
		func() {
			var events []models.OutboxEvent
			// Find unprocessed events
			db.Where("processed_at IS NULL").Order("created_at asc").Limit(10).Find(&events)

			for _, event := range events {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

				err := ch.PublishWithContext(ctx,
					"",     // exchange
					q.Name, // routing key
					false,  // mandatory
					false,  // immediate
					amqp.Publishing{
						ContentType: "application/json",
						Body:        []byte(event.Payload),
					})
				
				cancel() // Call cancel immediately after use

				if err != nil {
					log.Printf("Failed to publish event %s: %v", event.ID, err)
					continue
				}

				// Mark as processed
				now := time.Now()
				event.ProcessedAt = &now
				db.Save(&event)

				log.Printf("Successfully relayed event: %s", event.ID)
			}
		}()

		time.Sleep(5 * time.Second)
	}
}
