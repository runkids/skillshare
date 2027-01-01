# Production Dockerfile — lightweight single-binary image
# Build: docker build -f docker/production/Dockerfile -t skillshare .

# Stage 1: Build frontend assets
ARG NODE_VERSION=24
ARG PNPM_VERSION=12.6.0
ARG GO_VERSION=1.26.10
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-bookworm-slim AS ui-builder
ARG PNPM_VERSION
RUN npm install -g pnpm@${PNPM_VERSION}
WORKDIR /ui
COPY ui/package.json ui/pnpm-lock.yaml ui/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY ui/ ./
RUN pnpm run build

# Stage 2: Build Go binary
FROM golang:${GO_VERSION}-bookworm AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
# go.mod replaces bubbletea with this local copy.
COPY third_party ./third_party
RUN go mod download
COPY . .
ARG TARGETARCH=amd64
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /skillshare ./cmd/skillshare

# Stage 3: Minimal runtime
FROM debian:bookworm-slim
ARG VERSION=dev
RUN apt-get update && apt-get install -y --no-install-recommends \
    bash git ca-certificates curl tini && \
    rm -rf /var/lib/apt/lists/*
RUN useradd -r -u 10001 -s /usr/sbin/nologin skillshare && \
    mkdir -p /home/skillshare/.config/skillshare && \
    chown -R 10001:10001 /home/skillshare
COPY --from=go-builder /skillshare /usr/local/bin/skillshare
COPY --from=ui-builder /ui/dist /ui-dist
COPY docker/production/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh && printf '%s\n' "${VERSION}" > /ui-version

USER 10001
ENV HOME=/home/skillshare
WORKDIR /home/skillshare
EXPOSE 19420

ENTRYPOINT ["tini", "--", "/entrypoint.sh"]
CMD ["skillshare", "ui", "-g", "--host", "0.0.0.0", "--no-open"]
HEALTHCHECK --interval=10s --timeout=5s --retries=3 --start-period=10s \
  CMD curl -sf http://localhost:19420/api/health || exit 1
