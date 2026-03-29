FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY . .

RUN apk update && \
    apk upgrade && \
    apk add --no-cache ca-certificates && \
    update-ca-certificates && \
    cd be/pkg/pricing && \
    go mod download && \
    CGO_ENABLED=0 go build -o server main.go

FROM scratch

COPY --from=builder /app/be/pkg/pricing/server /
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080

CMD ["/server"]
