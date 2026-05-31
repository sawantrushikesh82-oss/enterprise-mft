FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/sync-engine ./cmd/sync-engine

FROM alpine:3.20

RUN apk add --no-cache ca-certificates rsync openssh-client

COPY --from=build /out/sync-engine /usr/local/bin/sync-engine

EXPOSE 9090

CMD ["sync-engine"]
