FROM --platform=$BUILDPLATFORM golang:1.26.4-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /observatory ./cmd/observatory
FROM alpine:3.22
COPY --from=build /observatory /usr/local/bin/observatory
ENTRYPOINT ["/usr/local/bin/observatory"]
