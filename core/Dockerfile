FROM golang:1.27.1-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY proto ./proto
COPY core ./core

FROM source AS test
RUN apk add --no-cache gcc musl-dev
RUN go vet ./core && CGO_ENABLED=1 go test -race ./core

FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -o /out/core ./core && mkdir -p /out/snapshots

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/core /app/core
COPY --from=build --chown=65532:65532 /out/snapshots /data/snapshots
EXPOSE 9090
ENTRYPOINT ["/app/core"]
