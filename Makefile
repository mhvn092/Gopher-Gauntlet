.PHONY: list next all watch help

list:
	@go run ./cmd/gauntlet list

next:
	@go run ./cmd/gauntlet next

watch:
	@go run ./cmd/gauntlet watch

all:
	@go run ./cmd/gauntlet all

help:
	@go run ./cmd/gauntlet help
