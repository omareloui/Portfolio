# syntax=docker/dockerfile:1
# Build on the same CPU type it will run on. From the repo root:
#   docker build -t geo geo-service

FROM debian:trixie-slim AS build
ARG BLOOD_VERSION=0.0.25
RUN apt-get update && apt-get install -y ca-certificates curl git clang libc6-dev
# Blood's own installer; it checks the download's SHA-256.
RUN curl -fsSL -o /tmp/install.sh https://raw.githubusercontent.com/anomalyco/blood/v${BLOOD_VERSION}/tools/install/install.sh \
    && sh /tmp/install.sh --version ${BLOOD_VERSION}
ENV PATH=/root/.blood/bin:$PATH
WORKDIR /src
COPY *.blood ./
RUN blood pkg lock && blood test && blood build geo.main -o /out/geo

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/geo /usr/local/bin/geo
COPY --chmod=755 run.sh /usr/local/bin/run-geo
RUN install -d -o 1001 -g 1001 /data
# 1001 owns the app data dirs on the pantheon host.
USER 1001:1001
VOLUME /data
ENTRYPOINT ["/usr/local/bin/run-geo"]
