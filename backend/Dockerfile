FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/rubidesk-bridge .

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app && mkdir -p /data && chown -R app:app /data
WORKDIR /app
COPY --from=build /out/rubidesk-bridge /app/rubidesk-bridge
COPY --from=build /src/migrations /app/migrations
USER app
ENV ADDR=:8080 DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/rubidesk-bridge"]
