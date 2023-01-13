#!/bin/sh

env
go run . wait-sql || exit 1
go run . fresh || exit 1
go run . seed || exit 1
go run . serve || exit 1
