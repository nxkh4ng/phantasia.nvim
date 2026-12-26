BIN := bin/phantasia
ifeq ($(OS), Windows_NT)
	BIN := bin/phantasia.exe
endif

.PHONY: dev-build verify-go test-go bench-go verify-lua fmt-lua typecheck-lua test-lua bench-lua

dev-build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) .

verify-go:
	go vet ./...
	golangci-lint fmt --diff
	go fix -diff ./...
	golangci-lint run
	go test -race -shuffle=on -count=1 ./...
	go build ./...

test-go:
	go test -race -shuffle=on -count=1 ./...

bench-go:
	go test -run='^$$' -bench=. -benchmem -count=1 ./...

verify-lua: fmt-lua typecheck-lua test-lua

fmt-lua:
	stylua --check .

typecheck-lua:
	@VIMRUNTIME="$$(nvim --headless --clean --cmd 'lua io.write(vim.env.VIMRUNTIME)' --cmd 'qa!')" \
		lua-language-server --check=. --check_format=pretty --checklevel=Warning

test-lua:
	@test -d deps/mini.test || (echo "missing deps/mini.test, clone https://github.com/nvim-mini/mini.test"; exit 1)
	nvim --headless --noplugin -u ./scripts/minimal_init.lua -c "lua MiniTest.run()"

bench-lua:
	nvim --headless --noplugin -u NONE \
		-c 'set rtp+=.' \
		-c 'luafile scripts/bench.lua' \
		-c 'qa!'
