#!/bin/sh
# Стартуем как root, чтобы починить владельца смонтированного тома Fly
# (том монтируется root'ом), затем роняем привилегии до пользователя app.
set -e
mkdir -p /data/uploads
chown -R app /data
exec su-exec app /app/server
