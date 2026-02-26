FROM golang:1.22-alpine AS builder

WORKDIR /app

# go mod tidy が依存解決・go.sum 生成を行う
COPY go.mod ./
COPY . .
RUN go mod tidy && go build -o server .

FROM alpine:3.19

WORKDIR /app
# wget は BusyBox 経由で alpine に含まれる（compose healthcheck で使用）
COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]
