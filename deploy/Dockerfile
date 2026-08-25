FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/webauthnd ./cmd/webauthnd
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/webauthnd /webauthnd
COPY configs /configs
ENTRYPOINT ["/webauthnd","-config","/configs/config.yaml"]
