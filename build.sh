#!/bin/sh
# Сторінка, потім сервер з нею всередині: виходить один файл gra.
set -e
cd "$(dirname "$0")"
(cd web && npm ci --no-audit --no-fund && npm run build)
(cd server && go build -trimpath -o ../gra ./cmd/server)
echo "Готово. Запуск: ./gra"
