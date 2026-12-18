FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/projectsphere ./cmd/projectsphere

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app \
    && mkdir -p /data/uploads && chown -R app /data
COPY --from=build /out/projectsphere /usr/local/bin/projectsphere
USER app
ENV UPLOAD_DIR=/data/uploads PORT=8080
VOLUME /data/uploads
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=20s --retries=5 CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["projectsphere"]
CMD ["serve"]
