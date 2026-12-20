FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY cmd/orders ./cmd/orders
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/orders ./cmd/orders

FROM scratch
COPY --from=build /out/orders /orders
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/orders"]
