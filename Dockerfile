FROM golang:1.21-alpine
ENV GOTOOLCHAIN=local
WORKDIR /app
COPY go.mod go.sum ./
COPY . .
RUN go build -o /app/bin .
CMD ["/app/bin", "--help"]
