FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /sucupira-rpg ./cmd/rpg

FROM alpine:3.20
RUN apk add --no-cache ttyd ca-certificates
COPY --from=builder /sucupira-rpg /usr/local/bin/sucupira-rpg

ENV PORT=8080
EXPOSE 8080
CMD ["sh", "-c", "ttyd -W -p ${PORT} /usr/local/bin/sucupira-rpg"]
