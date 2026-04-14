package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pbAkatsuki "Lab1/proto"
	pbHokage "Lab1/proto"

	"google.golang.org/grpc"

	amqp "github.com/rabbitmq/amqp091-go"
)

const hokageAddress = "10.35.168.31:50051"
const akatsukiAddress = "10.35.168.33:50052"

type Equipo struct {
	Name     string
	Attack   int
	Life     int
	BolsaRyo int
}

var equipo Equipo

func crearEquipo() {
	fmt.Println("------ Crear equipo ninja ------")

	fmt.Print("Ingrese el nombre del equipo: ")
	fmt.Scanln(&equipo.Name)

	fmt.Print("Ingrese el ataque: ")
	fmt.Scanln(&equipo.Attack)

	fmt.Print("Ingrese la vida: ")
	fmt.Scanln(&equipo.Life)

	fmt.Print("Ingrese saldo ryo inicial (sólo números): ")
	fmt.Scanln(&equipo.BolsaRyo)

	fmt.Println("Equipo creado correctamente")
}

func main() {

	connHokage, err := grpc.Dial(hokageAddress, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	defer connHokage.Close()

	hokageClient := pbHokage.NewHokageServiceClient(connHokage)

	connAkatsuki, err := grpc.Dial(akatsukiAddress, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	defer connAkatsuki.Close()

	akatsukiClient := pbAkatsuki.NewAkatsukiServiceClient(connAkatsuki)

	crearEquipo()

	for {

		escucharANBU()

		fmt.Println("\n======= Acciones =======")
		fmt.Println("1. Ver lista Akatsuki")
		fmt.Println("2. Atacar Akatsuki")
		fmt.Println("3. Reclamar recompensa")
		fmt.Println("4. Ver estadísticas")
		fmt.Println("5. Salir")
		fmt.Println("========================")

		var option int
		fmt.Scanln(&option)

		switch option {

		case 1:
			getAkatsukiList(hokageClient)

		case 2:
			attackAkatsuki(akatsukiClient)

		case 3:
			claimReward(hokageClient)

		case 4:
			VerEstadisticas()

		case 5:
			fmt.Println("Saliendo...")
			return
		}
	}
}

func escucharANBU() {

	conn, err := amqp.Dial("amqp://guest:guest@10.35.168.32:5672/")
	if err != nil {
		log.Fatal("Error conectando a RabbitMQ:", err)
		return
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Println(err)
		return
	}

	q, err := ch.QueueDeclare(
		"anbu_alerts", // nombre de la cola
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

	go func() {
		for msg := range msgs {
			fmt.Println("\n--- Alerta ANBU ---", string(msg.Body))
		}
	}()

}

func getAkatsukiList(client pbHokage.HokageServiceClient) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	res, err := client.GetAkatsukiList(ctx, &pbHokage.Empty{})
	if err != nil {
		log.Println("Error:", err)
		return
	}

	fmt.Println("\n--- Lista de Akatsukis ---")

	for _, a := range res.Akatsukis {

		fmt.Println(
			a.Name,
			"Ataque:", a.Attack,
			"Vida:", a.Life,
			"Estado:", a.State,
			"Recompensa:", a.Reward, "M ryo",
		)
	}
}

func attackAkatsuki(client pbAkatsuki.AkatsukiServiceClient) {

	var enemy string

	fmt.Print("Nombre del enemigo a atacar: ")
	fmt.Scanln(&enemy)

	req := &pbAkatsuki.CombatRequest{

		Team:   equipo.Name,
		Attack: int32(equipo.Attack),
		Life:   int32(equipo.Life),
		Enemy:  enemy,
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	res, err := client.StartCombat(ctx, req)
	if err != nil {

		log.Println("Error:", err)
		return
	}

	fmt.Println("Resultado del combate:", res.Result)
}

func claimReward(client pbHokage.HokageServiceClient) {

	var enemy string

	fmt.Print("Akatsuki capturado: ")
	fmt.Scanln(&enemy)

	req := &pbHokage.CaptureRequest{

		Team:     equipo.Name,
		Akatsuki: enemy,
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	res, err := client.ClaimReward(ctx, req)
	if err != nil {

		log.Println("Error:", err)
		return
	}

	fmt.Println("Recompensa recibida:", res.Reward, "M ryo")
	equipo.BolsaRyo += int(res.Reward)
}

func VerEstadisticas() {
	fmt.Println("\n------ Estadísticas ------")
	fmt.Println("Equipo:", equipo.Name)
	fmt.Println("Ataque:", equipo.Attack)
	fmt.Println("Vida:", equipo.Life)
	fmt.Println("Bolsa de Ryo:", equipo.BolsaRyo)

}
