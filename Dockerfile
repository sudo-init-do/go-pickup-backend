# Start from Go base image
FROM golang:1.25

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/api

EXPOSE 9090

CMD ["./main"]
