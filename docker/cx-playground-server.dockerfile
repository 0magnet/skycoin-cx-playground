# The server of the CX playground with the pages that `make site` built.
# Build it with `make server-image`, from the root of the repository.

FROM golang:1.27-alpine AS build
WORKDIR /build
COPY go.mod go.sum main.go ./
COPY vendor vendor
COPY n001_webapi n001_webapi
COPY n002_playground n002_playground
RUN CGO_ENABLED=0 go build -o cxplayground .

FROM busybox
WORKDIR /var/cxplayground
COPY --from=build /build/cxplayground ./
COPY examples examples
COPY _site _site
EXPOSE 5336
ENTRYPOINT ["/var/cxplayground/cxplayground"]
