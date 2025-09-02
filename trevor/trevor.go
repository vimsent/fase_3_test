package main

import (
	"context"
	"log"
	"net"

	pb "trevor/proto"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTrevorServiceServer
}

func (s *server) Distraccion(ctx context.Context, in *pb.TrevorRequest) (*pb.TrevorResponse, error) {
	log.Printf("Recibida petición de: %v", in.GetNotificar())
	test := "exito" // Use int32 to match protobuf types
	return &pb.TrevorResponse{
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
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTrevorServiceServer(grpcServer, &server{})

	log.Printf("Server starting on port 50052...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
