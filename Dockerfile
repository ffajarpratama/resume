FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY web ./web
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /resume .

FROM gcr.io/distroless/static-debian12
COPY --from=builder /resume /resume
EXPOSE 8080
ENTRYPOINT ["/resume"]
