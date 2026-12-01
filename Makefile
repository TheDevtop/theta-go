theta: $(wildcard cmd/*.go internal/*/*.go) go.mod go.sum
	go build -o theta ./cmd

test:
	go test ./...

clean:
	rm -f theta

.PHONY: test clean
