FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/trends ./cmd/trends

FROM alpine:3.20

RUN addgroup -S app && adduser -S app -G app

COPY --from=build /out/trends /app/trends

USER app

EXPOSE 8080

ENTRYPOINT ["/app/trends"]
