#!/bin/sh

go run ./cmd/aggregation_service wait-sql || exit 1
go run ./cmd/aggregation_service migrate || exit 1
go run ./cmd/aggregation_service seed || exit 1
exec go run ./cmd/aggregation_service serve || exit 1
