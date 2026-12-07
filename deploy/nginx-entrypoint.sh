#!/bin/sh
# 首次启动生成自签名证书；生产请替换 certs/ 下的证书。
set -eu
CERT=/etc/nginx/certs/server.crt
KEY=/etc/nginx/certs/server.key
mkdir -p /etc/nginx/certs
if [ ! -s "$CERT" ] || [ ! -s "$KEY" ]; then
    echo "生成自签名 TLS 证书（仅开发/内网使用）"
    openssl req -x509 -nodes -newkey rsa:2048 -days 3650 \
        -keyout "$KEY" -out "$CERT" \
        -subj "/CN=applog" 2>/dev/null
    chmod 600 "$KEY"
fi
exec nginx -g 'daemon off;'
