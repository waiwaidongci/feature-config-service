FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /feature-config-service ./cmd/feature-config-service
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /feature-config-service /feature-config-service
EXPOSE 8083
ENTRYPOINT ["/feature-config-service"]
