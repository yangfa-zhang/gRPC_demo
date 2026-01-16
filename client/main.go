package main

import (
	"context"
	"log"
	"time"

	pb "grpc_demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 连接服务器（使用 Dial 确保立即连接）
	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	log.Println("Connected to server successfully!")

	// 创建客户端
	c := pb.NewGreeterClient(conn)

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// 调用 SayHello 方法
	log.Println("=== Calling SayHello ===")
	helloResp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "Alice"})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	log.Printf("Response: %s", helloResp.GetMessage())

	// 调用 GetUser 方法
	log.Println("\n=== Calling GetUser ===")
	userResp, err := c.GetUser(ctx, &pb.UserRequest{UserId: 123})
	if err != nil {
		log.Fatalf("could not get user: %v", err)
	}
	log.Printf("User Info - ID: %d, Name: %s, Email: %s",
		userResp.GetUserId(),
		userResp.GetName(),
		userResp.GetEmail())
}