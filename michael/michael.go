package main

import (
	"context"
	"log"
	"time"

	pb "michael/proto"

	"google.golang.org/grpc"
)

const (
	address = "localhost:50051" // La dirección del servidor
)

func main() {
	//Esperar 2 segundos para iniciar a Michael
	//Para asegurarse de que el servidor este listo antes de que el cliente intente conectarse
	log.Println("Esperando 2 segundos para iniciar el programa...")
	time.Sleep(2 * time.Second)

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
	//ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	//defer cancel()

	// Use background context without timeout
	ctx := context.Background()
	//------------------------------------FASE 1------------------------------------
	operation := "solicitar_trabajo"
	log.Println("Michael solicita trabajo a Lester...")
	count := 0
	for {
		count++
		log.Printf("Intento %d", count)
		resp, err := client.MichaelOffer(ctx, &pb.MichaelRequest{Offer: operation})
		if err != nil {
			log.Fatalf("Error al enviar la operación: %v", err)
		}
		//Imprimir el resultado de la operación
		//El servidor gRPC devuelve un mensaje de tipo OperationResponse, que contiene el resultado de la operación
		if resp.POferta == "rechazo" {
			log.Printf("Lester no tiene oferta (10%% probabilidad)")
			log.Printf("Se vuelve a solicitar trabajo...")
			continue
		} else {
			log.Printf("Oferta de Lester:")
			log.Printf("Botín: %d\n", resp.Botin)
			log.Printf("Éxito Franklin: %d%%", resp.PFranklin)
			log.Printf("Éxito Trevor: %d%%", resp.PTrevor)
			log.Printf("Riesgo Policial: %d%%", resp.RPolicial)
			if resp.PFranklin > 50 || resp.PTrevor > 50 {
				if resp.RPolicial < 80 {
					log.Printf("Trabajo aceptado")
					end_phase := "aceptar"
					resp2, err := client.MichaelOffer(ctx, &pb.MichaelRequest{Offer: end_phase})
					if err != nil {
						log.Fatalf("Error al enviar la operación: %v", err)
					}
					if resp2.POferta == "end_phase" {
						log.Printf("Lester confirma fin de fase 1")
						break
					}
				}
			} else {
				log.Printf("Trabajo no cumple requisitos mínimos")
				log.Printf("Consultando a Lester por nueva oferta...")
			}
			time.Sleep(2 * time.Second)
		}
	}
	//--------------------------------------FIN FASE 1-----------------------------------

}
