# syntax=docker/dockerfile:1
#
# Image multi-architecture de edge-agent (linux/amd64 et linux/arm64).
# Go compile directement pour l'architecture cible depuis la machine de build :
# aucune émulation QEMU n'est nécessaire.

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG FAULT=
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X main.defaultFault=${FAULT}" \
    -o /out/edge-agent .

# Image finale sans shell ni gestionnaire de paquets, exécutée sans privilèges root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/edge-agent /edge-agent
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/edge-agent"]
