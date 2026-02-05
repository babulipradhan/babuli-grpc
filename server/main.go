package main

import (
	"log"
	"net"

	pbc "github.com/babulipradhan/babuli-grpc/proto/chatpb"
	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
	"google.golang.org/grpc"
)

func main() {
	listener, error := net.Listen("tcp", ":50051")
	if error != nil {
		log.Fatalf("failed to listen: %v", error)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterGreeterServer(grpcServer, &server{})
	pbc.RegisterChatServiceServer(grpcServer, &ChatServer{})
	log.Println("Server listening on :50051")
	if error := grpcServer.Serve(listener); error != nil {
		log.Fatalf("failed to serve: %v", error)
	}
}
