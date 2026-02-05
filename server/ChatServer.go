package main

import (
	pb "github.com/babulipradhan/babuli-grpc/proto/chatpb"
)

type ChatServer struct {
	pb.ChatServiceServer
}
