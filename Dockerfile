# Build stage
#
# CGO is required: the go-oidfed lib only compiles its PKCS#11 KMS (referenced
# by lighthouse) when cgo is enabled. The result is statically linked so it runs
# on the distroless static base image.
FROM golang:1.27 AS build
WORKDIR /src

# jwx v4 uses encoding/json/v2, which requires the jsonv2 experiment
ENV GOEXPERIMENT=jsonv2

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -ldflags="-linkmode external -extldflags=-static" -o /gangway ./cmd/gangway

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /gangway /usr/local/bin/gangway
WORKDIR /data
EXPOSE 8080
ENTRYPOINT ["gangway"]
