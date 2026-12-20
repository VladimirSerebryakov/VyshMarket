FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY cmd/payments ./cmd/payments
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/payments ./cmd/payments

FROM scratch
COPY --from=build /out/payments /payments
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/payments"]
