FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o togaf-service .

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/togaf-service .

ENV PORT=8080
ENV GEMINI_API_KEY=""

EXPOSE 8080

CMD ["./togaf-service"]
