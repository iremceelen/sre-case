FROM golang:1.26

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o test-app .

EXPOSE 8080

CMD ["./test-app"]