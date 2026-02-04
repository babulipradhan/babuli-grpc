package main

import (
	"context"
	"log"
	"strconv"
	"time"

	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	clientConn, error := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if error != nil {
		log.Fatalf("did not connect: %v", error)
	}
	defer clientConn.Close()
	client := pb.NewGreeterClient(clientConn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	for i := 0; i < 20; i++ {
		go func(i int) {
			message := "Babuli " + strconv.Itoa(i)
			reply, error := client.SayHello(ctx, &pb.HelloRequest{Name: message})
			if error != nil {
				log.Fatalf("could not greet: %v", error)
			}
			log.Printf("Sent message: %s and received reply: %s", message, reply.GetMessage())
		}(i)
	}
	time.Sleep(2 * time.Second)
}
