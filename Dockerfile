FROM golang:1.27-trixie AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/ingestion

FROM archlinux:base
COPY --from=build /out/ingestion /usr/local/bin/ingestion
USER 65532:65532
ENTRYPOINT [ "/usr/local/bin/ingestion" ]
