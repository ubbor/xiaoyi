FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o xiaoyi-svr .

FROM alpine:3.20
WORKDIR /app
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai
COPY --from=builder /app/xiaoyi-svr .
EXPOSE 8080
CMD ["./xiaoyi-svr"]
