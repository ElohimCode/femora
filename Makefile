.PHONY: build test vet clean

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/modulr ./cmd/modulr

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin
