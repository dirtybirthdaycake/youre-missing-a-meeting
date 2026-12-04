# Headless reminder service (ymmd). Build from the desktop/ directory:
#   docker build -f deploy/Dockerfile -t ymmd .
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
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

FROM alpine:3.20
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
