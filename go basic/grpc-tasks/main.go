// main.go

package main

import (
    "fmt"
    "log"
    "net"

    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"

    pb "github.com/ayushvyasgit/grpc-tasks/gen"
    "github.com/ayushvyasgit/grpc-tasks/server"
)

func main() {
    // 1. Open a TCP port
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    // 2. Create a gRPC server (we'll add interceptors here later)
    grpcServer := grpc.NewServer()

    // 3. Register our implementation
    pb.RegisterTaskServiceServer(grpcServer, server.NewTaskServer())

    // 4. Enable reflection — lets tools like grpcurl discover your API
    reflection.Register(grpcServer)

    fmt.Println("gRPC server running on :50051")

    // 5. Block and serve
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}