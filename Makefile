.PHONY: proto server client clean

# 生成 proto 代码
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/greeter.proto

# 下载依赖
deps:
	go mod tidy

# 运行服务端
server:
	go run server/main.go

# 运行客户端
client:
	go run client/main.go

# 清理生成的文件
clean:
	rm -f proto/*.pb.go

# 完整构建流程
build: proto deps
	@echo "Build complete!"

# 安装 protoc 插件
install-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest