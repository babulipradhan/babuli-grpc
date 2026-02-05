package main

import (
	"io"
	"log"

	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
)

/*
Bidirectional streaming RPCs where both sides send a sequence of messages using a read-write stream.
The two streams operate independently, so clients and servers can read and write in whatever order
they like: for example, the server could wait to receive all the client messages before writing
its responses, or it could alternately read a message then write a message, or some other combination of

	reads and writes. The order of messages in each stream is preserved.
*/
func (s *server) BidirectionalHello(stream pb.Greeter_BidirectionalHelloServer) error {
	log.Println("BidirectionalHello started")

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			log.Println("Client closed stream")
			return nil
		}
		if err != nil {
			log.Printf("Recv error: %v", err)
			return err
		}
		if req == nil {
			log.Println("Received nil request, skipping")
			continue
		}

		log.Printf("Received: %s", req.Name)

		reply := &pb.HelloReply{
			Message: "Hello " + req.Name,
		}

		if err := stream.Send(reply); err != nil {
			log.Printf("Send error: %v", err)
			return err
		}
	}
}
