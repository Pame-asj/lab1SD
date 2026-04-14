FROM golang:1.21

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o akatsuki ./akatsuki

EXPOSE 50052

CMD ["./akatsuki"]