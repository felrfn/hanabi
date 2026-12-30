FROM node:24-alpine AS ui
WORKDIR /src/ui
RUN corepack enable
COPY ui/package.json ui/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY ui ./
RUN mkdir -p /src/internal/web && pnpm build

FROM golang:1.26-alpine AS backend
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY --from=ui /src/internal/web/dist ./internal/web/dist
ARG VERSION=dev
ARG GIT_HASH=none
ARG BUILD_DATE
RUN CGO_ENABLED=1 go build -tags embedui \
    -ldflags "-X github.com/felrfn/hanabi/internal/build.Version=${VERSION} -X github.com/felrfn/hanabi/internal/build.GitHash=${GIT_HASH} -X github.com/felrfn/hanabi/internal/build.BuildDate=${BUILD_DATE}" \
    -o /out/hanabi ./cmd/hanabi

FROM alpine:3.22
RUN apk add --no-cache ca-certificates sqlite tzdata wget ffmpeg \
    && adduser -D -u 10001 hanabi \
    && mkdir -p /var/lib/hanabi /etc/hanabi \
    && chown -R hanabi:hanabi /var/lib/hanabi /etc/hanabi \
    && chmod 700 /var/lib/hanabi /etc/hanabi
COPY --from=backend /out/hanabi /usr/local/bin/hanabi
USER hanabi
EXPOSE 8080
VOLUME ["/var/lib/hanabi", "/etc/hanabi"]
ENV HANABI_DATA_DIR=/var/lib/hanabi \
    HANABI_CONFIG_DIR=/etc/hanabi \
    HANABI_LISTEN_ADDR=0.0.0.0:8080 \
    HANABI_DATABASE_PATH=/var/lib/hanabi/hanabi.db \
    HANABI_MEDIA_ROOT=/var/lib/hanabi/media \
    HANABI_CREDENTIAL_KEY=/etc/hanabi/credential.key
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/hanabi"]
CMD ["serve"]
