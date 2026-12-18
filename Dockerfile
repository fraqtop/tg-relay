FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /relay .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /relay /relay
EXPOSE 8080
CMD ["/relay"]
