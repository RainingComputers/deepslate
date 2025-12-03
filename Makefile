.PHONY: test fmt lint clean up libdpsl pypiwheel publish

DYTHON_DIR = pkg/runtimes/dython

test: libdpsl
	go test ./... 2>&1 | grep -v "no test files"

	$(call uv, pytest deepslate/tests)

pypiwheel: libdpsl
	rm -rf dist/ build/ *.egg-info
	uv run python3 -m build --wheel

libdpsl:
	CGO_ENABLED=1 go build \
		-buildmode=c-archive \
		-ldflags="-s -w" \
		-o pkg/libdpsl/libdpsl.a \
		./pkg/libdpsl/

	clang -shared -fPIC -O3 \
		$$(python3-config --cflags) \
		$(DYTHON_DIR)/deepslate/libdpsl.c pkg/libdpsl/libdpsl.a \
		$$(python3-config --embed --ldflags) \
		-framework Security -lresolv \
		-Wl,-x -Wl,-dead_strip \
		-o $(DYTHON_DIR)/deepslate/libdpsl.so

	strip -x $(DYTHON_DIR)/deepslate/libdpsl.so

fmt:
	gofmt -w .
	goimports -w .
	golines --max-len=90 -w .

	$(call uv, black deepslate)

	npx prettier --write .

lint:
	go vet ./...
	$(call check_line_length, *.go, *transpiler_test.go)

	npx prettier --check .

	$(call uv, mypy deepslate)
	$(call uv, flake8 deepslate)
	$(call uv, black --check deepslate)
	$(call uv, mypy ../../../setup.py)
	$(call uv, flake8 ../../../setup.py)
	$(call uv, black --check ../../../setup.py)
	$(call check_line_length, *.py)

clean:
	go clean -testcache
	go clean -cache

	$(call py_rm_dirs, __pycache__, .mypy_cache, .pytest_cache, *.egg-info)
	$(call py_rm_files, *.pyc)
	rm -rf dist/ build/
	rm -rf $(DYTHON_DIR)/deepslate/libdpsl.so $(DYTHON_DIR)/deepslate/libdpsl.so.dSYM

up:
	go install github.com/segmentio/golines@latest
	go install golang.org/x/tools/cmd/goimports@latest

	uv sync

define uv
	cd $(DYTHON_DIR) && uv run python3 -m $(strip $(1))
endef

define check_line_length
	find . -path "./.venv" -prune -o -name "$(strip $(1))" $(if $(2),! -name "$(strip $(2))",) \
		-exec awk 'length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"; exit 1}' {} \;
endef

define py_rm_dirs
	$(foreach dir, $1 $2 $3 $4 $5, $(if $(strip $(dir)), \
		find . -path "./.venv" -prune -o -type d -name "$(strip $(dir))" \
		-exec rm -rf {} +;))
endef

define py_rm_files
	$(foreach file, $1 $2 $3 $4 $5, $(if $(strip $(file)), \
		find . -path "./.venv" -prune -o -type f -name "$(strip $(file))" \
		-exec rm -f {} +;))
endef