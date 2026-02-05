package main

import (
	"io"
	"log"

	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
)

//Client streaming RPCs where the client writes a sequence of messages and sends them to the server,
// again using a provided stream. Once the client has finished writing the messages,
// it waits for the server to read them and return its response. Again gRPC guarantees message ordering
// within an individual RPC call.

func (s *server) LotsOfGreetings(stream pb.Greeter_LotsOfGreetingsServer) error {
	log.Println("LotsOfGreetings was invoked")
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.HelloReply{Message: "All greetings received"})
		}

		if err != nil {
			return err
		}
		log.Printf("Received: %v", in.GetName())
	}
}
