# Build stage
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /hello .

# Runtime stage: just the static binary
FROM scratch
COPY --from=build /hello /hello
ARG VERSION=dev
ENV VERSION=$VERSION
EXPOSE 8080
USER 65534
ENTRYPOINT ["/hello"]
