package rabbitmq

import (
	"catalog-service/internal/config"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQClient(cfg *config.RabbitMQConfig) *Client {
	amqpURL := fmt.Sprintf("amqp://%s:%s@%s/", cfg.User, cfg.Password, cfg.URL)
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		slog.Error("Не вдалося підключитися до RabbitMQ:", "amqpURL", amqpURL, "error", err.Error())
		panic("rabbitmq error")
	}

	ch, err := conn.Channel()
	if err != nil {
		slog.Error("Не вдалося відкрити канал RabbitMQ:", "error", err.Error())
		panic("rabbitmq error")
	}

	// Обязательно объявляем очередь при старте приложения!
	// Это идемпотентная операция: если очередь уже есть, RabbitMQ просто ничего не сделает.
	_, err = ch.QueueDeclare(
		"video_tasks", // имя очереди
		true,          // durable - сохранять сообщения на диск (переживут рестарт брокера)
		false,         // delete when unused - не удалять, если нет воркеров
		false,         // exclusive - доступна другим подключениям
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		slog.Error("Не вдалося оголосити чергу:", "error", err.Error())
		panic("rabbitmq error")
	}

	slog.Info("Успішне підключення до RabbitMQ, черга 'video_tasks' готова")

	return &Client{
		conn:    conn,
		channel: ch,
	}
}

func (c *Client) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *Client) PublishEvent(ctx context.Context, queueName string, event any) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("помилка маршалізації події: %w", err)
	}

	err = c.channel.Publish(
		"",        // exchange (используем дефолтный)
		queueName, // routing key (имя очереди)
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent, // Сообщение не пропадет при падении RabbitMQ
			ContentType:  "application/json",
			Body:         body,
		},
	)

	if err != nil {
		return fmt.Errorf("помилка публікації в RabbitMQ: %w", err)
	}

	return nil
}
