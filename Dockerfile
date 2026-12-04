FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server ./cmd/server

FROM alpine
WORKDIR /app
COPY --from=build /app/server .
EXPOSE 8080
CMD ["./server"]
