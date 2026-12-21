FROM golang:alpine AS builder

# 设置工作目录
WORKDIR /app

# 配置环境变量
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

ARG VERSION=dev
ARG COMMIT=unknown

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN go build -ldflags="-s -w -X 'main.version=${VERSION}' -X 'main.commit=${COMMIT}'" -o main ./cmd/system

FROM alpine:latest AS prod

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

ENV TZ=Asia/Shanghai

COPY --from=builder /app/main .

COPY --from=builder /app/config/alice.yaml ./config/alice.yaml

CMD ["./main"]