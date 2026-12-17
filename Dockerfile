FROM node:22-alpine AS webbuild
WORKDIR /web
COPY web/package*.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build
FROM golang:1.24-alpine AS gobuild
WORKDIR /src
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /montessori ./cmd/server
FROM alpine:3.21
RUN apk add --no-cache ffmpeg yt-dlp && addgroup -S montessori && adduser -S -G montessori montessori && mkdir -p /data /downloads && chown montessori:montessori /data /downloads
COPY --from=gobuild /montessori /usr/local/bin/montessori
COPY --from=webbuild /web/dist /opt/montessori/web
USER montessori
ENV MONTESSORI_LISTEN=0.0.0.0:8080 MONTESSORI_STATE_PATH=/data/state.json MONTESSORI_WEB_DIR=/opt/montessori/web MONTESSORI_DOWNLOAD_DIR=/downloads
EXPOSE 8080
CMD ["/usr/local/bin/montessori"]
