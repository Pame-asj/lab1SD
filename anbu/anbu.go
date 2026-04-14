package main

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {

	conn, err := amqp.Dial("amqp://guest:guest@10.35.168.32:5672/")
	if err != nil {
		log.Fatal("Error conectando a RabbitMQ:", err)
	}
	defer conn.Close()

	ch, _ := conn.Channel()
	defer ch.Close()

	ch.QueueDeclare(
		"combates",
		false,
		false,
		false,
		false,
		nil,
	)

	ch.QueueDeclare(
		"combate_eventos",
		false,
		false,
		false,
		false,
		nil,
	)

	msgs, err := ch.Consume(
		"combates",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	fmt.Println("ANBU esperando registros de combate...")

	forever := make(chan bool)

	go func() {
		for msg := range msgs {
			fmt.Println("Registro ANBU:", string(msg.Body))

			ch.Publish(
				"",
				"combate_eventos",
				false,
				false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        msg.Body,
				},
			)
		}
	}()

	<-forever
}
