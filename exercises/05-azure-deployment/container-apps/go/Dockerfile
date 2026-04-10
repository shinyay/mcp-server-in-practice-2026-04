FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o mcp-server .

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=build /app/mcp-server .
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s CMD wget -q --spider http://localhost:8000/health || exit 1
ENTRYPOINT ["./mcp-server"]
