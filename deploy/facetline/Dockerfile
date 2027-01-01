# Every role and tool in one static binary. Built from the root of the repository.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY db db
COPY engine engine
COPY internal internal
COPY server server
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/facetline ./server/cmd/facetline \
 && mkdir -p /out/journal

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/facetline /facetline
# A new volume takes the owner of the directory it covers.
COPY --from=build --chown=nonroot:nonroot /out/journal /var/lib/facetline/journal
ENTRYPOINT ["/facetline"]
