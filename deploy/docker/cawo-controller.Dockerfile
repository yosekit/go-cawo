# Сборка контроллера для Docker Desktop / kind (локальный образ, imagePullPolicy: IfNotPresent).
FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
ENV GOTOOLCHAIN=auto
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/cawo-controller ./cmd/cawo-controller

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/cawo-controller /usr/local/bin/cawo-controller
ENTRYPOINT ["/usr/local/bin/cawo-controller"]
