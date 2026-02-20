package service

import (
	"context"
	errPkg "distributed-payment-service/pkg/errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"distributed-payment-service/internal/messaging"
	"distributed-payment-service/internal/repository"
	"distributed-payment-service/pkg/logger"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

type PaymentService struct {
	Repo   *repository.PaymentRepository
	Redis  *redis.Client
	Rabbit *messaging.Rabbit
}

type PaymentEvent struct {
	ID string `json:"id"`
}

func (s *PaymentService) Create(ctx context.Context, amount float64, idemKey string) (string, error) {

	if idemKey == "" {
		return "", errPkg.ErrMissingKey
	}

	redisKey := "payment:" + idemKey

	ok, err := s.Redis.SetNX(ctx, redisKey, "1", 5*time.Minute).Result()
	if err != nil {
		logger.Log.Error("error set nx with key ", err.Error())
		return "", err
	}
	if !ok {
		return "", errPkg.ErrDuplicate
	}

	id := uuid.New().String()

	if err := s.Repo.Create(ctx, id, amount); err != nil {
		logger.Log.Error("error create payment ", err.Error())
		return "", err
	}

	event := PaymentEvent{ID: id}
	body, _ := json.Marshal(event)

	err = s.Rabbit.Ch.Publish(
		"",
		"payment_queue",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return "", err
	}

	return id, nil
}
