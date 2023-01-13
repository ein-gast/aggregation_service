#!/bin/sh

cd "$(dirname "$0")"
gzip -d < aggregation_service.tar.gz | docker load
docker-compose up -d
echo "OK"

