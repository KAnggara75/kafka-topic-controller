# -------- BUILD STAGE --------
FROM golang:1.27.5-bookworm AS builder

WORKDIR /build

# Install dependency untuk CGO + Kafka
RUN apt-get update && apt-get install -y \
    git \
    ca-certificates \
    build-essential \
    librdkafka-dev \
 && rm -rf /var/lib/apt/lists/*

# Cache dependency
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary (CGO wajib aktif; runs per target platform via QEMU)
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=1 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} \
    go build -ldflags="-w -s" -trimpath \
    -o kafka-topic-controller ./main.go


# -------- RUNTIME STAGE --------
FROM debian:bookworm-slim

# Install runtime dependency (WAJIB untuk confluent)
RUN apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    librdkafka1 \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /build/kafka-topic-controller .

# Optional: security hardening (numeric UID:GID required for K8s runAsNonRoot)
RUN groupadd -g 10001 appuser && useradd -u 10001 -g 10001 -s /usr/sbin/nologin appuser
USER 10001:10001

ENV PORT=8081
ENV TZ=Asia/Jakarta

EXPOSE 8081

CMD ["./kafka-topic-controller"]
