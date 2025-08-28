package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "michael/proto"

	"google.golang.org/grpc"
)

const (
	address = "localhost:50051" // La dirección del servidor
)

func main() {
	//Esperar 5 segundos antes de iniciar el cliente 1
	//Para asegurarse de que el servidor este listo antes de que el cliente intente conectarse
	log.Println("Esperando 5 segundos para iniciar al cliente 1 ...")
	time.Sleep(5 * time.Second)

	//Conectar al servidor gRPC
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Error al conectar al servidor: %v", err)
	}
	defer conn.Close()

	//Crear un nuevo cliente gRPC
	//pb es el paquete generado por el compilador de gRPC a partir del archivo proto
	client := pb.NewLesterServiceClient(conn)

	// 3. Preparamos el contexto y los datos para la llamada remota.
	//    Un contexto puede llevar deadlines, cancelaciones, y otros valores a través
	//    de las llamadas.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	operation := "request_job"
	//Enviar la operación al servidor gRPC
	//El servidor gRPC espera un mensaje de tipo OperationRequest, que contiene la operación a realizar
	resp, err := client.MichaelOffer(ctx, &pb.MichaelRequest{Offer: operation})
	if err != nil {
		log.Fatalf("Error al enviar la operación: %v", err)
	}

	//Imprimir el resultado de la operación
	//El servidor gRPC devuelve un mensaje de tipo OperationResponse, que contiene el resultado de la operación
	fmt.Println("Resultado de la operación '%s': %s\n", operation, resp.Message)
}
