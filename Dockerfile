# syntax=docker/dockerfile:1

FROM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# templ + sqlc output is committed; only the front-end bundle is built here.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go run ./tools/assets && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/portfolio ./cmd/portfolio && \
    mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/portfolio /portfolio
COPY --from=build --chown=nonroot:nonroot /out/data /data

# Keep the Go heap small: the whole site fits in a few MB.
ENV ADDR=:8080 \
    DB_PATH=/data/portfolio.db \
    GOMEMLIMIT=24MiB \
    GOGC=50 \
    TRUST_PROXY=1 \
    SECURE_COOKIES=1

VOLUME /data
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/portfolio"]
