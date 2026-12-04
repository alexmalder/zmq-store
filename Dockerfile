# Build stage
FROM git.homeserver.local/devopsfaith/golang:1.26.10 AS builder

WORKDIR /src

# Cache dependencies separately from source changes
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a static Linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./...

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /app /app

EXPOSE 5555

ENTRYPOINT ["/app"]
