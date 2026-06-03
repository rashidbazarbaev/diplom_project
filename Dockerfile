FROM golang:1.26.3-alpine3.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . . 
RUN CGO_ENABLED=0 GOOS=linux go build -o diplom_project ./cmd/app/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/diplom_project .

EXPOSE 8080

CMD [ "./diplom_project" ]