FROM node:24 AS dashboard
WORKDIR /web
COPY internal/dashboard/web/package.json internal/dashboard/web/package-lock.json ./
RUN npm ci
COPY internal/dashboard/web/ ./
RUN npm run build

FROM golang:1.27.1 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=dashboard /web/dist ./internal/dashboard/web/dist
RUN CGO_ENABLED=0 go build -p 2 -trimpath -o /entropy ./cmd/entropy

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/.entropy && chown -R 10001:10001 /app
WORKDIR /app
COPY --from=build /entropy /usr/local/bin/entropy
COPY examples/transjakarta/entropy.yaml examples/transjakarta/entropy.yaml
USER 10001:10001
EXPOSE 8080
VOLUME ["/app/.entropy"]
CMD ["entropy", "demo"]
