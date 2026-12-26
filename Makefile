BIN := bin/phantasia
ifeq ($(OS), Windows_NT)
	BIN := bin/phantasia.exe
endif

.PHONY: verify build test-go test-lua typecheck-lua

verify: typecheck-lua test-lua
	go vet ./...
	golangci-lint run
	go fix -diff ./...
	go test -race -shuffle=on -count=1 ./...
	go build ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) .

test-go:
	go test -race -shuffle=on -count=1 ./...

test-lua:
	@test -d deps/mini.test || (echo "missing deps/mini.test, clone https://github.com/nvim-mini/mini.test"; exit 1)
	nvim --headless --noplugin -u ./scripts/minimal_init.lua -c "lua MiniTest.run()"

typecheck-lua:
	@VIMRUNTIME="$$(nvim --headless --clean --cmd 'lua io.write(vim.env.VIMRUNTIME)' --cmd 'qa!')" \
		lua-language-server --check=. --check_format=pretty --checklevel=Warning
