SRC = $(wildcard cmd/*.go internal/*/*.go) go.mod go.sum
TARGETS = linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 freebsd-amd64

theta: $(SRC)
	go build -o theta ./cmd

all: $(TARGETS:%=theta-%.gz)

theta-%.gz: $(SRC)
	CGO_ENABLED=0 GOOS=$(word 1,$(subst -, ,$*)) GOARCH=$(word 2,$(subst -, ,$*)) go build -o theta-$* ./cmd
	gzip -f theta-$*

test:
	go test ./...

clean:
	rm -f theta theta-*.gz

.PHONY: all test clean
