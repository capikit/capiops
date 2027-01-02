# capiops in a container: a server by default, or any command of cops.
# See docs/en/server/docker.md.
#
# The published image does not compile anything: .github/workflows/image.yml gives
# the signed files of a release in place of the stage "build", with the same names.

FROM oven/bun:1.5-alpine AS ui
WORKDIR /src/internal/ui/web
COPY internal/ui/web/package.json internal/ui/web/bun.lock ./
RUN bun install --frozen-lockfile
COPY internal/ui/web ./
RUN bun --bun run build

FROM golang:1.27.5-alpine AS build
RUN apk add --no-cache make
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN make -s helpers
COPY --from=ui /src/internal/ui/dist internal/ui/dist
COPY --from=ui /src/internal/ui/web/node_modules internal/ui/web/node_modules
RUN go run github.com/capikit/checks/cmd/licenses ./cmd/cops > /THIRD_PARTY_NOTICES.txt
ARG VERSION=dev
ARG TARGETARCH
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/capikit/capiops/internal/cli.version=$VERSION" -o /capiops_linux_$TARGETARCH ./cmd/cops

FROM alpine:3.23
LABEL org.opencontainers.image.title="capiops" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/capikit/capiops" \
      org.opencontainers.image.description="Manage many Linux servers over SSH"
# ssh is what connects to the hosts, and it needs a name for who runs it. git brings
# the projects of a setup.yaml.
RUN apk add --no-cache ca-certificates git openssh-client tzdata \
    && adduser -D -u 1000 -h /data capiops \
    && install -d -m 0700 -o capiops -g capiops /data
ARG TARGETARCH
COPY --from=build --chmod=755 /capiops_linux_$TARGETARCH /usr/local/bin/cops
COPY LICENSE NOTICE /usr/share/licenses/capiops/
COPY --from=build --chmod=644 /THIRD_PARTY_NOTICES.txt /usr/share/licenses/capiops/
USER capiops
WORKDIR /data
ENV CAPIOPS_HOME=/data
ENTRYPOINT ["cops"]
CMD ["server", "run"]
