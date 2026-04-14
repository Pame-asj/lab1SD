package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"sync"

	pb "Lab1/proto"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedHokageServiceServer
}

var akatsukis []*pb.Akatsuki
var mu sync.Mutex

func addAkatsuki(name string) {
	Reward := int32(5 + rand.Intn(5))

	newEnemy := &pb.Akatsuki{
		Name:   name,
		Attack: int32(60 + rand.Intn(40)),
		Life:   int32(120 + rand.Intn(100)),
		State:  "Localizado",
		Reward: Reward,
	}

	mu.Lock()
	akatsukis = append(akatsukis, newEnemy)
	mu.Unlock()

	fmt.Println("Nuevo Akatsuki agregado a la lista:", name)
	fmt.Println("Recompensa por capturarlo:", Reward)
}

func (s *server) GetAkatsukiList(ctx context.Context, req *pb.Empty) (*pb.AkatsukiList, error) {

	fmt.Println("Equipo solicitó lista")

	return &pb.AkatsukiList{
		Akatsukis: akatsukis,
	}, nil
}

func (s *server) ClaimReward(ctx context.Context, req *pb.CaptureRequest) (*pb.RewardResponse, error) {

	fmt.Println("Equipo", req.Team, "capturó a", req.Akatsuki)

	for _, a := range akatsukis {

		if a.Name == req.Akatsuki {

			if a.State == "Capturado" {

				return &pb.RewardResponse{
					Reward: a.Reward,
				}, nil
			}

			a.State = "Capturado"

			return &pb.RewardResponse{
				Reward: a.Reward,
			}, nil
		}
	}

	return &pb.RewardResponse{Reward: 0}, nil
}

func main() {

	go escuchaANBU()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterHokageServiceServer(grpcServer, &server{})

	fmt.Println("Hokage corriendo en puerto 50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
