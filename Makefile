BIN := bin/phantasia
ifeq ($(OS), Windows_NT)
	BIN := bin/phantasia.exe
endif

.PHONY: vet build test test-lua lint fix fmt clean verify

vet:
	go vet ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) .

test:
	go test -race -shuffle=on -count=1 ./...

test-lua:
	nvim --headless --noplugin -u ./scripts/minimal_init.lua -c "lua MiniTest.run()"

lint:
	golangci-lint run

fix:
	go fix ./...

fmt:
	golangci-lint fmt

clean:
	rm -rf bin

verify: vet lint fix fmt test build
