# syntax=docker/dockerfile:1

# The build stage runs on the builder's platform and cross-compiles (pure Go).
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# templ + sqlc output is committed; only the front-end bundle is built here.
ARG GIT_SHA=dev TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go run ./tools/assets && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.commit=${GIT_SHA}" -o /out/portfolio ./cmd/portfolio && \
    mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/portfolio /portfolio
# Writable by 1001 when run without the host mount (docker run, make docker).
COPY --from=build --chown=1001:1001 /out/data /data

# Keep the Go heap small: the whole site fits in a few MB.
ENV ADDR=:8080 \
    DB_PATH=/data/portfolio.db \
    GOMEMLIMIT=24MiB \
    GOGC=50 \
    TRUST_PROXY=1 \
    SECURE_COOKIES=1

# 1001: the owner of the app data dirs on the pantheon host.
USER 1001:1001
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/portfolio"]
