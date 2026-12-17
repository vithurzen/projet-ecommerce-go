FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server ./cmd/server
RUN go build -o ssh ./cmd/ssh

FROM alpine
WORKDIR /app
COPY --from=build /app/server .
COPY --from=build /app/ssh .
EXPOSE 8080 23234
CMD ["./server"]
