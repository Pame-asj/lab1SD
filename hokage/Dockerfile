FROM golang:1.21

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o hokage ./hokage

EXPOSE 50051

CMD ["./hokage"]