PROJECT:=apiserver

# make build: 编译二进制文件
.PHONY: build
build:
	export CGO_ENABLED=0 && \
	export GOOS=linux && \
	export GOARCH=amd64 && \
	go build -o apiserver cmd/apiserver.go

# make run: 本地运行程序
.PHONY: run
run:
	go run cmd/apiserver.go server -c config/config.yaml

# make help: 查看命令帮助文档
.PHONY: help
help:
	@echo "Usage:"
	@sed -n 's/^#//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'