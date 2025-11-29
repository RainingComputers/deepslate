.PHONY: test fmt lint clean up libdpsl pypiwheel publish

pypiwheel: libdpsl
	rm -rf dist/ build/
	find . -maxdepth 1 -name "*.egg-info" -type d -exec rm -rf {} + 2>/dev/null || true
	uv run python3 -m build --wheel

libdpsl:
	CGO_ENABLED=1 go build -buildmode=c-archive \
		-ldflags="-s -w" \
		-o pkg/libdpsl/libdpsl.a \
		./pkg/libdpsl/

	cd pkg/runtimes/dython/deepslate && clang -shared -fPIC -O3 \
		$$(python3-config --cflags) \
		libdpsl.c ../../../libdpsl/libdpsl.a \
		$$(python3-config --embed --ldflags) \
		-framework CoreFoundation -framework Security -lresolv \
		-Wl,-x -Wl,-dead_strip \
		-o libdpsl.so

	strip -x pkg/runtimes/dython/deepslate/libdpsl.so

test: libdpsl
	go test ./... 2>&1 | grep -v "no test files"

	cd pkg/runtimes/dython && uv run python3 -m pytest deepslate/tests

fmt:
	gofmt -w .
	golines --max-len=90 -w .

	cd pkg/runtimes/dython && uv run python3 -m black deepslate

lint:
	go vet ./...
	find . -name "*.go" ! -name "*transpiler_test.go" -exec awk 'length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"; exit 1}' {} \;

	cd pkg/runtimes/dython && uv run python3 -m mypy deepslate
	cd pkg/runtimes/dython && uv run python3 -m flake8 deepslate
	cd pkg/runtimes/dython && uv run python3 -m black --check deepslate
	cd pkg/runtimes/dython && uv run python3 -m mypy ../../../setup.py
	cd pkg/runtimes/dython && uv run python3 -m flake8 ../../../setup.py
	cd pkg/runtimes/dython && uv run python3 -m black --check ../../../setup.py
	find . -path "./.venv" -prune -o -name "*.py" -exec awk 'length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"; exit 1}' {} \;

clean:
	find . -path "./.venv" -prune -o -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
	find . -path "./.venv" -prune -o -type d -name ".mypy_cache" -exec rm -rf {} + 2>/dev/null || true
	find . -path "./.venv" -prune -o -type d -name ".pytest_cache" -exec rm -rf {} + 2>/dev/null || true
	find . -path "./.venv" -prune -o -type d -name "*.egg-info" -exec rm -rf {} + 2>/dev/null || true
	find . -path "./.venv" -prune -o -type f -name "*.pyc" -exec rm -f {} + 2>/dev/null || true

	rm -rf dist/ build/ 2>/dev/null || true
	rm -rf pkg/runtimes/dython/deepslate/libdpsl.so pkg/runtimes/dython/deepslate/libdpsl.so.dSYM 2>/dev/null || true

	go clean -testcache
	go clean -cache

up:
	go install github.com/segmentio/golines@latest
	go install golang.org/x/tools/cmd/goimports@latest

	uv sync

