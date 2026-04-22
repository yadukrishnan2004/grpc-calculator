package main

import (
	"context"
	"log"
	"net"
	pb "grpc-day1/proto"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCalculatorServiceServer
}

func (s *server) Add(ctx context.Context, req *pb.CalRequest) (*pb.CalResponce, error) {
	result := req.A + req.B
	log.Printf("addition called %d + %d = %d\n", req.A, req.B, result)
	return &pb.CalResponce{
		Result: result,
	}, nil
}

func (s *server) Sub(ctx context.Context, req *pb.CalRequest) (*pb.CalResponce, error) {
	result := req.A - req.B
	log.Printf("substraction called %d - %d = %d\n", req.A, req.B, result)
	return &pb.CalResponce{
		Result: result,
	}, nil
}
func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	g := grpc.NewServer()
	pb.RegisterCalculatorServiceServer(g, &server{})

	log.Println("Server is running on port 50051")
	if err := g.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
