FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -o plataforma-treinos ./api

FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/plataforma-treinos .
COPY --from=builder /app/api/data ./api/data

EXPOSE 8080
CMD ["./plataforma-treinos"]
