- protoc -Iproto --go_opt=module=github.com/babulipradhan/babuli-grpc --go_out=. --go-grpc_opt=module=github.com/babulipradhan/babuli-grpc --go-grpc_out=. proto/*.proto

- go mod init github.com/babulipradhan/babuli-grpc
- go mod tidy

- go run .\server\main.go
- go run .\client\main.go