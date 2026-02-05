package main

import (
	pb "github.com/babulipradhan/babuli-grpc/proto/hellopb"
)

type server struct {
	pb.GreeterServer
}
