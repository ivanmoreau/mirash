.PHONY: build test generate clean

build:
	go build ./cmd/mirash

test:
	go test ./...

generate:
	go generate ./parser/...

clean:
	rm -f parser/parser.go mirash
