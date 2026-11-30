FROM golang:1.24-bookworm AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/ ./cmd/platform-api ./cmd/inspect-map

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=build /out/ /app/

EXPOSE 8080

CMD ["/app/platform-api"]
