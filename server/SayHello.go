package main

import (
	"context"
	"log"

	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
)

// Unary RPC where the client sends a single request to the server and gets a single response back,
// just like a normal function call.
func (s *server) SayHello(ctx context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received: %v", in.GetName())
	return &pb.HelloReply{Message: "Hello " + in.GetName()}, nil
}
