FROM golang:1.22-alpine

WORKDIR /app

RUN go install github.com/air-verse/air@v1.52.3

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Use Air for live reloading
CMD ["air", "-c", ".air.toml"]
