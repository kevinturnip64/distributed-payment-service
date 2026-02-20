package main

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"distributed-payment-service/internal/config"
	"distributed-payment-service/internal/handler"
	"distributed-payment-service/internal/messaging"
	"distributed-payment-service/internal/repository"
	"distributed-payment-service/internal/service"
	"distributed-payment-service/internal/worker"
	"distributed-payment-service/pkg/db"
	"distributed-payment-service/pkg/logger"

	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	logger.Init()

	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found")
	}

	logger.Init()

	cfg := config.Load()

	db, err := database.New(cfg.PostgresURL)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Redis Password raw: '%s'\n", cfg.RedisPassword)
	fmt.Printf("Redis Password Length: %d\n", len(cfg.RedisPassword))

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	repo := repository.NewPaymentRepository(db)

	fmt.Println("REDIS_ADDR:", cfg.RedisAddr)
	fmt.Println("REDIS_PASSWORD:", os.Getenv("REDIS_PASSWORD"))
	fmt.Println("RABBIT_URL:", cfg.RabbitURL)

	rabbit, err := messaging.New(cfg.RabbitURL)
	if err != nil {
		panic(err)
	}

	svc := &service.PaymentService{
		Repo:   repo,
		Redis:  redisClient,
		Rabbit: rabbit,
	}

	h := handler.NewHandler(svc)

	err = worker.Start(rabbit.Ch, *repo)
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	r.POST("/payments", h.CreatePayment)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.Run(":8080")
}
