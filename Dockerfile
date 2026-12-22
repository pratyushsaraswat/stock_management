FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o stocky .

FROM alpine:3.21
RUN adduser -D stocky
USER stocky
COPY --from=builder /app/stocky /stocky
EXPOSE 8080
ENTRYPOINT ["/stocky"]
