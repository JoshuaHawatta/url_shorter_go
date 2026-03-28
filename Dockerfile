# Stage 1: BUILD
FROM golang:1.25.0-alpine AS builder

WORKDIR /app
RUN apk add --no-cache gcc musl-dev
COPY . .

RUN CGO_ENABLED=1 go build -o main .

# Stage 2: RODANDO IMAGEM
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 8080
CMD ["./main"]
