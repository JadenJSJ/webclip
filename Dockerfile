# syntax=docker/dockerfile:1.7

FROM node:24-bookworm-slim AS frontend
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.25.12-bookworm AS backend
WORKDIR /src
RUN apt-get update \
    && apt-get install --yes --no-install-recommends build-essential ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=frontend /src/web/dist ./web/dist
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
ARG REPOSITORY=JadenJSJ/webclip
RUN version="${VERSION#v}" \
    && CGO_ENABLED=1 go build -trimpath \
    -ldflags "-s -w -X github.com/JadenJSJ/webclip/internal/buildinfo.Version=${version} -X github.com/JadenJSJ/webclip/internal/buildinfo.Commit=${COMMIT} -X github.com/JadenJSJ/webclip/internal/buildinfo.BuildDate=${BUILD_DATE} -X github.com/JadenJSJ/webclip/internal/buildinfo.Repository=${REPOSITORY}" \
    -o /out/webclip ./cmd/webclip

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install --yes --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home --uid 10001 webclip \
    && install -d -o webclip -g webclip /data
COPY --from=backend /out/webclip /usr/local/bin/webclip
USER webclip
VOLUME ["/data"]
EXPOSE 8080
ENV WEBCLIP_ADDR=:8080 \
    WEBCLIP_BASE_PATH=/ \
    WEBCLIP_DATA_DIR=/data \
    WEBCLIP_AUTO_UPDATE=false
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["webclip", "healthcheck"]
ENTRYPOINT ["webclip"]
CMD ["serve"]
