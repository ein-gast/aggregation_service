#!/bin/sh

. ./docker/target_production || exit 1

rsync -rv ./build/aggregation_service.tar.gz ./docker/production/docker-compose.yaml ./docker/production/up.sh "$TARGET_HOST":"$TARGET_PATH"/ || exit 1
ssh "$TARGET_HOST" "$TARGET_PATH"/up.sh || exit 1
