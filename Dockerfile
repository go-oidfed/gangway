# Build stage
#
# NOTE: go.mod currently uses `replace` directives pointing at the sibling
# ../lib and ../lighthouse repositories. For a Docker build, publish the module
# (or remove the replaces) so the dependencies can be resolved from the module
# proxy, or copy the sibling repositories into the build context.
FROM golang:1.26 AS build
WORKDIR /src

# jwx v4 uses encoding/json/v2, which requires the jsonv2 experiment
ENV GOEXPERIMENT=jsonv2

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO is required: the go-oidfed lib only compiles its PKCS#11 KMS (referenced
# by lighthouse) when cgo is enabled. The result is statically linked so it runs
# on the distroless static base image.
RUN CGO_ENABLED=1 go build -ldflags="-linkmode external -extldflags=-static" -o /gangway ./cmd/gangway

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /gangway /usr/local/bin/gangway
WORKDIR /data
ENTRYPOINT ["gangway"]
