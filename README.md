# gRPC Demo

一个简单的 gRPC 服务示例，包含服务端和客户端。

## 项目结构

```
gRPC_demo/
├── proto/              # Proto 文件目录
│   ├── greeter.proto   # 服务定义
│   └── greeter.pb.go   # 生成的 Go 代码
├── server/             # 服务端
│   └── main.go
├── client/             # 客户端
│   └── main.go
├── go.mod
└── README.md
```

## 服务说明

这个示例定义了一个 `Greeter` 服务，包含两个方法：

1. **SayHello**: 简单的问候方法
   - 请求：`HelloRequest` (name: string)
   - 响应：`HelloReply` (message: string)

2. **GetUser**: 获取用户信息
   - 请求：`UserRequest` (user_id: int64)
   - 响应：`UserReply` (user_id, name, email)

## 使用步骤

### 1. 安装 protoc 编译器

```bash
# macOS
brew install protobuf

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 2. 生成 gRPC 代码

```bash
cd gRPC_demo

# 生成 Go 代码
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/greeter.proto
```

### 3. 下载依赖

```bash
go mod tidy
```

### 4. 运行服务端

```bash
go run server/main.go
```

输出：
```
Server is running on port :50051
```

### 5. 运行客户端（新开终端）

```bash
go run client/main.go
```

输出：
```
=== Calling SayHello ===
Response: Hello, Alice!

=== Calling GetUser ===
User Info - ID: 123, Name: User_123, Email: user123@example.com
```

## 关键概念

### Proto 文件

定义服务接口和消息格式：

```protobuf
service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply) {}
}

message HelloRequest {
  string name = 1;
}
```

### 服务端实现

实现 proto 定义的服务接口：

```go
type server struct {
    pb.UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
    return &pb.HelloReply{
        Message: fmt.Sprintf("Hello, %s!", req.GetName()),
    }, nil
}
```

### 客户端调用

创建连接并调用远程方法：

```go
conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
c := pb.NewGreeterClient(conn)
resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: "Alice"})
```

## 扩展建议

1. **添加认证**: 使用 TLS 证书
2. **错误处理**: 使用 gRPC 状态码
3. **拦截器**: 添加日志、监控等中间件
4. **流式传输**: 支持双向流
5. **负载均衡**: 使用服务发现和负载均衡器