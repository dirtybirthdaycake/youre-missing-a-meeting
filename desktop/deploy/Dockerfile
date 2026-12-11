# Headless reminder service (ymmd). Build from the desktop/ directory:
#   docker build -f deploy/Dockerfile -t ymmd .
# Base images are pinned by digest (multi-arch index) so a retagged image
# cannot change the build; Dependabot's docker ecosystem keeps them current (#210).
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:cf2fc05a29c7c40e7e14c6528ed5ca016d2b82daa1104c8004d9679589c7ed4d AS build
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOARM="${TARGETVARIANT#v}" CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/ymmd ./cmd/ymmd

FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 ymmd \
 && mkdir -p /state && chown ymmd /state
COPY --from=build /out/ymmd /usr/local/bin/ymmd
USER ymmd
ENV YMM_STATE_DIR=/state
VOLUME ["/state"]
EXPOSE 8080
HEALTHCHECK --interval=1m --timeout=5s --start-period=2m \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["ymmd", "--listen", ":8080"]
