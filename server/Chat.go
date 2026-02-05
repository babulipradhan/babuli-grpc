package main

import (
	"fmt"
	"io"
	"log"

	pb "github.com/babulipradhan/babuli-grpc/proto/chatpb"
)

func (s *ChatServer) Chat(stream pb.ChatService_ChatServer) error {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		log.Printf("Received %s from %s", msg.Message, msg.User)
		// Echo back
		if err := stream.Send(&pb.ChatMessage{
			User:    "Server",
			Message: fmt.Sprintf("Ack: %s's %s", msg.User, msg.Message),
		}); err != nil {
			return err
		}
	}
}
