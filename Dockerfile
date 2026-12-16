FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/ . ./mocks/dhl ./mocks/postnord ./mocks/ups

FROM alpine:3.22.2 AS runtime
USER 65532:65532
ENTRYPOINT ["/service"]

FROM runtime AS dhl
COPY --from=build /out/dhl /service

FROM runtime AS postnord
COPY --from=build /out/postnord /service

FROM runtime AS ups
COPY --from=build /out/ups /service

FROM runtime AS shipit
COPY --from=build /out/shipit /service
