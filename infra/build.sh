#!/bin/sh

mkdir tmp || true

if ! [ -f ".env" ] && [ -f ".env.example" ]; then
    cp .env.example .env
fi

go mod tidy
go mod vendor
go build -o main
