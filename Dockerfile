# ── Stage 1: Build ──────────────────────────────────────────────
FROM golang:1.22-bookworm AS builder

RUN apt-get update && apt-get install -y \
    libtesseract-dev \
    libleptonica-dev \
    tesseract-ocr \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o ocr-backend .

# ── Stage 2: Runtime ─────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    libtesseract5 \
    tesseract-ocr \
    tesseract-ocr-ind \
    tesseract-ocr-eng \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/ocr-backend .

EXPOSE 8000
CMD ["./ocr-backend"]
