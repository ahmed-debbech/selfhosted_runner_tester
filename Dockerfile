# Build stage: the Go toolchain comes from this image, not from the host.
FROM golang:1.24-alpine AS build
ENV CGO_ENABLED=0
WORKDIR /src
COPY go.mod *.go ./
RUN go vet ./... && go test ./... && go build -o /hello .

# Runtime stage: just the static binary
FROM scratch
COPY --from=build /hello /hello
ARG VERSION=dev
ENV VERSION=$VERSION
EXPOSE 8080
USER 65534
ENTRYPOINT ["/hello"]
