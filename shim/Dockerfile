FROM golang:1.24-alpine AS build
WORKDIR /src
COPY shim/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/llm-alias .
FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/llm-alias /usr/local/bin/llm-alias
USER app
EXPOSE 8080
ENTRYPOINT ["llm-alias"]
