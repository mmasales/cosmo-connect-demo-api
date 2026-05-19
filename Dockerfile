FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go build -o demo-api .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/demo-api .
EXPOSE 8080
CMD ["./demo-api"]