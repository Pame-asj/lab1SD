package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"time"

	pb "Lab1/proto"

	"google.golang.org/grpc"

	amqp "github.com/rabbitmq/amqp091-go"
)

type server struct {
	pb.UnimplementedAkatsukiServiceServer
}

var enemies = make(map[string]*pb.Akatsuki)

func generarAkatsuki() {
	names := []string{"Itachi", "Kisame", "Nagato", "Sasori"}

	for {
		time.Sleep(20 * time.Second)

		Name := names[rand.Intn(len(names))]
		Attack := int32(rand.Intn(40) + 60)
		Life := int32(rand.Intn(100) + 120)

		enemies[Name] = &pb.Akatsuki{
			Name:   Name,
			Attack: Attack,
			Life:   Life,
			State:  "Localizado",
		}

		fmt.Println("Nuevo Akatsuki detectado:", Name)

		sendAkatsuki(Name)

	}

}

func sendAkatsuki(name string) {

	conn, err := amqp.Dial("amqp://guest:guest@10.35.168.32:5672/")
	if err != nil {
		return
	}

	ch, _ := conn.Channel()
	ch.QueueDeclare("akatsukis_detectados", false, false, false, false, nil)

	ch.Publish(
		"",
		"akatsukis_detectados",
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(name),
		},
	)

	ch.Close()
	conn.Close()
}

func (s *server) StartCombat(ctx context.Context, req *pb.CombatRequest) (*pb.CombatResult, error) {

	fmt.Println("Solicitud de combate recibida")

	enemy, exists := enemies[req.Enemy]

	if !exists {

		fmt.Println("Akatsuki no encontrado")

		return &pb.CombatResult{
			Result: "enemy_not_found",
		}, nil
	}

	if enemy.State == "En Combate" {

		fmt.Println("Akatsuki ya está en combate")

		return &pb.CombatResult{
			Result: "busy",
		}, nil
	}

	if enemy.State == "Capturado" {

		fmt.Println("Akatsuki ya fue capturado")

		return &pb.CombatResult{
			Result: "already_captured",
		}, nil
	}

	team := NinjaTeam{
		Name:   req.Team,
		Attack: int(req.Attack),
		Life:   int(req.Life),
	}

	result := StartCombat(team, enemy)

	fmt.Println("Resultado del combate:", result)

	return &pb.CombatResult{
		Result: result,
	}, nil
}

func main() {

	rand.Seed(time.Now().UnixNano())

	go generarAkatsuki()

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterAkatsukiServiceServer(grpcServer, &server{})

	fmt.Println("Servidor Akatsuki corriendo en puerto 50052")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
