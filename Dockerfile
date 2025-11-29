FROM golang:1.24.5

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o bin/main ./cmd/ticket-booking-app/app/main.go 

CMD ["./bin/main"]