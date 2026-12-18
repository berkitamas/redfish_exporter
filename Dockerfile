FROM golang:1.27.5-alpine3.25 AS source

ARG REVERSION=unknown
ARG BRANCH=unknown
ARG TIME

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
RUN apk add --no-cache --upgrade make ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM golangci/golangci-lint:v2.16.0-alpine AS lint-tool

FROM source AS lint
COPY --from=lint-tool /usr/bin/golangci-lint /usr/bin/golangci-lint
RUN golangci-lint config verify && golangci-lint run ./...

FROM source AS builder
RUN set -eu; \
    set -- "REVERSION=$REVERSION" "BRANCH=$BRANCH"; \
    if [ -n "${TIME:-}" ]; then set -- "$@" "TIME=$TIME"; fi; \
    make build "$@"

FROM source AS package
RUN apk add --no-cache --upgrade abuild abuild-sudo openrc \
    && adduser -D -h /home/packager packager \
    && addgroup packager abuild \
    && mkdir -p /packages /out /go/pkg/mod \
    && chown -R packager:packager /src /packages /out /go/pkg/mod \
    && chmod -R u+w /go/pkg/mod
ENV HOME=/home/packager \
    REPODEST=/packages \
    PACKAGER_PRIVKEY=/home/packager/redfish-local.rsa
WORKDIR /src/scripts/alpine
USER packager
RUN set -eu; \
    (umask 077; \
        openssl genrsa -out "$PACKAGER_PRIVKEY" 2048; \
        openssl rsa -in "$PACKAGER_PRIVKEY" -pubout -out "$PACKAGER_PRIVKEY.pub"; \
        chmod 0644 "$PACKAGER_PRIVKEY.pub")

# abuild verifies signatures when it generates the local APK index.
USER root
RUN cp "$PACKAGER_PRIVKEY.pub" /etc/apk/keys/
USER packager
RUN set -eu; \
    abuild -r; \
    set -- /packages/scripts/"$(apk --print-arch)"/redfish_exporter-*.apk; \
    if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then \
        echo 'Expected exactly one redfish_exporter APK' >&2; exit 1; \
    fi; \
    cp "$1" "$PACKAGER_PRIVKEY.pub" /out/

FROM scratch AS apk-artifacts
COPY --from=package /out/ /

FROM alpine:3.25.1 AS runtime
RUN apk add --no-cache --upgrade ca-certificates
COPY --from=builder /src/build/redfish_exporter /usr/local/bin/redfish_exporter
COPY config.yml.example /etc/prometheus/redfish_exporter.yml
CMD ["/usr/local/bin/redfish_exporter","--config.file","/etc/prometheus/redfish_exporter.yml"]
