package main

import (
	"log"
	"strconv"

	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
)

/*
Server streaming RPCs where the client sends a request to the server and gets a stream to read
a sequence of messages back. The client reads from the returned stream until there are no more messages.

	gRPC guarantees message ordering within an individual RPC call.
*/
func (s *server) LotsOfReplies(in *pb.HelloRequest, stream pb.Greeter_LotsOfRepliesServer) error {
	log.Println("LotsOfReplies was invoked")
	for i := range 10 {
		log.Printf("Sending message %d for %v", i, in.GetName())
		response := strconv.Itoa(i) + ". Hello " + in.GetName() + "!"
		stream.Send(&pb.HelloReply{Message: response})
	}

	return nil
}
