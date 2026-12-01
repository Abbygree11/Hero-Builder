FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/herobuilder ./cmd/herobuilder
RUN go run ./cmd/compendium-sync -dir /out/compendium

FROM alpine:3.23
RUN apk add --no-cache ca-certificates && addgroup -S hb && adduser -S -G hb hb
COPY --from=build /out/herobuilder /usr/local/bin/herobuilder
COPY --from=build /out/compendium /opt/hb/compendium
USER hb
ENTRYPOINT ["/usr/local/bin/herobuilder"]
