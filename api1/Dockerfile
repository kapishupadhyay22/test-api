# ----- Stage 1: Build -----
# $TARGETPLATFORM is an automatic arg (e.g., "linux/arm64")
# We explicitly tell the 'FROM' to use this platform.
ARG TARGETPLATFORM
FROM --platform=$TARGETPLATFORM golang:1.21-alpine AS builder

# $TARGETARCH is also an automatic arg (e.g., "arm64")
ARG TARGETARCH
WORKDIR /app
COPY main.go .

# Use $TARGETARCH for the Go build command
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -o /app/server -ldflags="-w -s" main.go

# ----- Stage 2: Final Image -----
# Use $TARGETPLATFORM again to ensure the final image
# matches the build platform.
ARG TARGETPLATFORM
FROM --platform=$TARGETPLATFORM alpine:latest

COPY --from=builder /app/server /server
RUN chmod +x /server

EXPOSE 8080
CMD ["/server"]