FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server ./cmd/server
RUN go build -o ssh ./cmd/ssh
RUN go build -o seed ./cmd/seed

FROM alpine
WORKDIR /app
COPY --from=build /app/server .
COPY --from=build /app/ssh .
COPY --from=build /app/seed .
EXPOSE 8080 23234
CMD ["./server"]
