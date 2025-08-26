FROM golang:1.22 as build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /bin/ledgerd ./cmd/ledgerd

FROM gcr.io/distroless/base-debian12
ENV HTTP_ADDR=:8080
ENV PG_DSN=postgres://ledger:ledger@db:5432/ledger?sslmode=disable
COPY --from=build /bin/ledgerd /bin/ledgerd
EXPOSE 8080
ENTRYPOINT ["/bin/ledgerd"]
