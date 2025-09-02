package main

import (
	"context"
	"log"
	"net"

	pb "franklin/proto"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedFranklinServiceServer
}

func (s *server) Distraccion(ctx context.Context, in *pb.FranklinRequest) (*pb.FranklinResponse, error) {
	log.Printf("Recibida petición de: %v", in.GetNotificar())
	test := "exito" // Use int32 to match protobuf types
	return &pb.FranklinResponse{
		// Assuming your pb.MichaelResponse has an appropriate field
		// For example, if it has a field called "Value":
		Resultado: test,
	}, nil
	/*
		test := int32(99) // Use int32 to match protobuf types
		return &pb.MichaelResponse{
			// Assuming your pb.MichaelResponse has an appropriate field
			// For example, if it has a field called "Value":
			RPolicial: test,
		}, nil
	*/

}

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterFranklinServiceServer(grpcServer, &server{})
	log.Printf("Server starting on port 50052...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
