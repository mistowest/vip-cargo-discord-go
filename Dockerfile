FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vip-bot .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && addgroup -S bot && adduser -S bot -G bot
WORKDIR /app
COPY --from=build /out/vip-bot /usr/local/bin/vip-bot
RUN mkdir -p /app/data && chown -R bot:bot /app
USER bot
ENV DATABASE_PATH=/app/data/vip.db
ENTRYPOINT ["/usr/local/bin/vip-bot"]
