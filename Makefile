YEAR ?= 2026
DAY ?= 01
INPUT ?= inputs/$(YEAR)/day$(DAY).txt

.PHONY: build test fmt run fetch

build:
	go build ./...

test:
	go test ./...

fmt:
	go fmt ./...

run:
	go run ./$(YEAR)/day$(DAY) "$(INPUT)"

fetch:
	@set -eu; \
	if [ -z "$${AOC_SESSION:-}" ]; then \
		printf '%s\n' 'Set AOC_SESSION to your Advent of Code session token.' >&2; \
		exit 1; \
	fi; \
	if [ -e "$(INPUT)" ]; then \
		printf 'Input already exists at %s\n' "$(INPUT)"; \
		exit 0; \
	fi; \
	mkdir -p "$(dir $(INPUT))"; \
	tmp=$$(mktemp "$(INPUT).XXXXXX"); \
	trap 'rm -f "$$tmp"' EXIT; \
	printf 'cookie = "session=%s"\n' "$$AOC_SESSION" | \
		curl --disable --config - --fail --silent --show-error --output "$$tmp" \
		"https://adventofcode.com/$(YEAR)/day/$(patsubst 0%,%,$(DAY))/input"; \
	mv -n "$$tmp" "$(INPUT)"; \
	printf 'Input available at %s\n' "$(INPUT)"
