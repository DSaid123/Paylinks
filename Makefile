.PHONY: run up down build

run:
\tGOWORK=off go run ./cmd/ledgerd

build:
\tGOWORK=off go build ./cmd/ledgerd

up:
\tdocker compose up --build

down:
\tdocker compose down -v
