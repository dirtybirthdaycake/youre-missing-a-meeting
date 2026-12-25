# Headless reminder service (ymmd). Build from the desktop/ directory:
#   docker build -f deploy/Dockerfile -t ymmd .
# Base images are pinned by digest (multi-arch index) so a retagged image
# cannot change the build; Dependabot's docker ecosystem keeps them current (#210).
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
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

FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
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
