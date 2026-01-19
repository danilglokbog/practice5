FROM golang:1.21

WORKDIR /app

COPY . .

RUN go build -o exchange_server .

CMD ["./exchange_server"]