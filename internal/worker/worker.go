package worker

import (
	amqp "github.com/rabbitmq/amqp091-go"

	"distributed-payment-service/internal/repository"
)

type PaymentEvent struct {
	ID string `json:"id"`
}

func Start(ch *amqp.Channel, repo repository.PaymentRepository) error {

	_, err := ch.QueueDeclare(
		"payment_queue", // name
		true,            // durable
		false,           // auto delete
		false,           // exclusive
		false,           // no-wait
		nil,             // args
	)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(
		"payment_queue",
		"",
		false, // auto-ack false (important)
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// worker loop
	go func() {
		for d := range msgs {
			// process
			d.Ack(false)
		}
	}()

	return nil
}
