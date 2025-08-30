package main

import (
	"context"
	"encoding/csv"
	"log"
	"net"
	"os"
	"strconv"

	// Importamos el código generado por protoc
	pb "lester/proto" // Reemplaza con el path de tu módulo

	"google.golang.org/grpc"
)

// Definimos una struct para nuestro servidor. Debe embeber el UnimplementedGreeterServer.
// Esto asegura la compatibilidad hacia adelante si se añaden más RPCs al servicio.
type server struct {
	pb.UnimplementedLesterServiceServer
	offers []*pb.MichaelResponse
}

func NewServer() *server {
	s := &server{}
	s.loadOffersFromCSV("ofertas_lester.csv")
	return s
}

func (s *server) loadOffersFromCSV(filename string) {
	// Open the CSV file
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("Error opening CSV file: %v", err)
	}
	defer file.Close()

	// Create CSV reader
	reader := csv.NewReader(file)
	reader.Comment = '#'        // Allow comments in CSV
	reader.FieldsPerRecord = -1 // Allow variable number of fields

	// Read all records
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Error reading CSV: %v", err)
	}

	// Skip header row and parse data
	for i, record := range records {
		if i == 0 { // Skip header
			continue
		}

		if len(record) >= 4 {
			botin, _ := strconv.ParseUint(record[0], 10, 64)
			pFranklin, _ := strconv.ParseInt(record[1], 10, 32)
			pTrevor, _ := strconv.ParseInt(record[2], 10, 32)
			rPolicial, _ := strconv.ParseInt(record[3], 10, 32)

			offer := &pb.MichaelResponse{
				Botin:     botin,
				PFranklin: int32(pFranklin),
				PTrevor:   int32(pTrevor),
				RPolicial: int32(rPolicial),
			}
			s.offers = append(s.offers, offer)
		}
	}

	log.Printf("Loaded %d offers from CSV", len(s.offers))
}

// MichaelOffer es la implementación de la función definida en el archivo .proto.
// Esta es la lógica real que se ejecuta cuando un cliente llama a este RPC.
func (s *server) MichaelOffer(ctx context.Context, in *pb.MichaelRequest) (*pb.MichaelResponse, error) {
	log.Printf("Recibida petición de: %v", in.GetOffer())

	// For now, return the first offer from CSV
	// You can modify this logic based on the request content
	if len(s.offers) > 0 {
		return s.offers[2], nil
	}

	// Fallback if no CSV data loaded
	return &pb.MichaelResponse{
		Botin:     150000,
		PFranklin: 27,
		PTrevor:   60,
		RPolicial: 30,
	}, nil
}

func main() {
	// Create the server with loaded CSV data
	s := NewServer()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterLesterServiceServer(grpcServer, s)

	log.Printf("Server starting on port 50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
