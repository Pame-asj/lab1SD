package main

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func escuchaANBU() {
	conn, err := amqp.Dial("amqp://guest:guest@10.35.168.32:5672/")
	if err != nil {
		log.Fatal("Error conectando a RabbitMQ:", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	q, err := ch.QueueDeclare(
		"anbu_reports",
		false,
		false,
		false,
		false,
		nil,
	)

	msgs, err := ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	fmt.Println("Hokage escuchando reportes de ANBU...")

	go func() {
		for msg := range msgs {
			nombre := string(msg.Body)
			fmt.Println("ANBU reporta nuevo enemigo:", nombre)
			addAkatsuki(nombre)
		}
	}()
}

func sendCombatLog(message string) {

	conn, err := amqp.Dial("amqp://guest:guest@10.35.168.32:5672/")
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	defer ch.Close()

	q, err := ch.QueueDeclare(
		"combats",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}

	err = ch.Publish(
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Mensaje enviado:", message)
}
