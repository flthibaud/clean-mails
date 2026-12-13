# syntax=docker/dockerfile:1

# ---- 1. Front: build the React app ------------------------------------------
FROM node:22-alpine AS web
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# ---- 2. Back: build the Go binary with the front embedded --------------------
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/clean-mails ./cmd/clean-mails
# Empty data dir owned by the distroless "nonroot" user (uid 65532), so a new
# named volume mounted on /data inherits the right owner.
RUN mkdir -p /out/data

# ---- 3. Runtime: static binary only ------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/clean-mails /clean-mails
COPY --from=build --chown=65532:65532 /out/data /data
ENV ADDR=0.0.0.0:3000 \
    DATA_DIR=/data
EXPOSE 3000
VOLUME ["/data"]
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/clean-mails", "healthcheck"]
ENTRYPOINT ["/clean-mails"]
