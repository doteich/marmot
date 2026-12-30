# Stage 1: Build Vue 3 SPA
FROM node:24-alpine AS builder

RUN npm install -g pnpm@10

WORKDIR /app

COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

# Stage 2: Serve static assets with Nginx and reverse-proxy /api and /ws
FROM nginx:alpine

ENV CLOUD_UPSTREAM=marmot-cloud:3000
ENV EDGE_UPSTREAM=marmot-edge:3001
# Restrict envsubst to upstream variables so Nginx $uri/$host/$http_upgrade stay intact
ENV NGINX_ENVSUBST_FILTER=^(CLOUD_UPSTREAM|EDGE_UPSTREAM)$

COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf.template /etc/nginx/templates/default.conf.template

EXPOSE 80

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
