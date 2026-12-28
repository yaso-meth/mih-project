# syntax=docker/dockerfile:1.7

#============== 1. Flutter Web Build Stage ========================================================
FROM debian:bookworm-slim AS builder

ENV DEBIAN_FRONTEND=noninteractive \
	FLUTTER_HOME=/opt/flutter \
	PATH="/opt/flutter/bin:/opt/flutter/bin/cache/dart-sdk/bin:${PATH}"

RUN apt-get update && apt-get install -y --no-install-recommends \
	ca-certificates \
	curl \
	git \
	unzip \
	xz-utils \
	&& rm -rf /var/lib/apt/lists/*

ARG FLUTTER_VERSION=3.44.8
RUN git clone --depth 1 --branch ${FLUTTER_VERSION} https://github.com/flutter/flutter.git ${FLUTTER_HOME} \
	&& git config --global --add safe.directory ${FLUTTER_HOME} \
	&& flutter precache --web

WORKDIR /app

COPY pubspec.* ./
RUN flutter pub get

COPY . .

RUN flutter build web -t lib/main_prod.dart --release 

#============== 2. Nginx Runtime Stage ============================================================
FROM nginx:alpine AS runtime

RUN rm -f /etc/nginx/conf.d/default.conf

COPY <<'EOF' /etc/nginx/conf.d/mih-app.conf
server {
    listen 83;
    server_name _;

    root /usr/share/nginx/html;
    index index.html;

    gzip on;
    gzip_types text/plain text/css application/javascript application/json image/svg+xml;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff2|wasm)$ {
        expires 7d;
        add_header Cache-Control "public, immutable";
        try_files $uri =404;
    }

    location = /index.html {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
    }
}
EOF

COPY --from=builder /app/build/web /usr/share/nginx/html

EXPOSE 83

CMD ["nginx", "-g", "daemon off;"]
