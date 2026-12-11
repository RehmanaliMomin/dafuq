.PHONY: build test race parity integration lint bench

build:
	go build -ldflags "-s -w" -o dafuq ./cmd/dafuq

test:
	go test ./...

race:
	go test -race -count=1 ./...

parity:
	DAFUQ_PARITY_REPORT=$(CURDIR)/docs/PARITY.md go test ./internal/rules -run TestParity -count=1 -v | grep PARITY

integration: build
	python3 -I test/integration/shells.py ./dafuq

lint:
	go vet ./...
	golangci-lint run

bench: build
	python3 tools/bench/bench.py 30 "dafuq version=./dafuq version" \
	  "dafuq suggest=./dafuq suggest --command 'git psuh' --output \"git: 'psuh' is not a git command\""

demo: build
	vhs tools/demo/demo.tape
