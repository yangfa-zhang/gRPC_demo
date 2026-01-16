package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "grpc_demo/proto"

	"google.golang.org/grpc"
)

// server 实现 Greeter 服务
type server struct {
	pb.UnimplementedGreeterServer
}

// SayHello 实现 SayHello 方法
func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received: %v", req.GetName())
	return &pb.HelloReply{
		Message: fmt.Sprintf("Hello, %s!", req.GetName()),
	}, nil
}

// GetUser 实现 GetUser 方法
func (s *server) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.UserReply, error) {
	log.Printf("Get user: %d", req.GetUserId())

	// 模拟从数据库获取用户信息
	return &pb.UserReply{
		UserId: req.GetUserId(),
		Name:   fmt.Sprintf("User_%d", req.GetUserId()),
		Email:  fmt.Sprintf("user%d@example.com", req.GetUserId()),
	}, nil
}

func main() {
	// 监听端口
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// 创建 gRPC 服务器
	s := grpc.NewServer()

	// 注册服务
	pb.RegisterGreeterServer(s, &server{})

	log.Printf("Server is running on port :50051")

	// 启动服务
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}