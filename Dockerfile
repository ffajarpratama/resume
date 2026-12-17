# Gunakan tag minor terbaru yang kompatibel dengan go.mod, atau golang:alpine untuk latest
FROM golang:alpine AS builder
WORKDIR /src

# Patch package bawaan alpine (opsional, membantu kalau scanner mengecek builder stage)
RUN apk upgrade --no-cache

COPY go.mod go.sum* ./
RUN go mod download

COPY *.go ./
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /resume .

# Gunakan tag :nonroot agar tidak jalan sebagai root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /resume /resume
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/resume"]