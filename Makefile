.PHONY: test fmt lint clean up

test:
	go test ./... 2>&1 | grep -v "no test files"

	cd pkg/runtimes/dython && poetry run python3 -m pytest deepslate/tests

fmt:
	gofmt -w .
	golines --max-len=90 -w .

	cd pkg/runtimes/dython && poetry run python3 -m black deepslate

lint:
	go vet ./...
	find . -name "*.go" ! -name "*transpiler_test.go" -exec awk 'length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"; exit 1}' {} \;

	cd pkg/runtimes/dython && poetry run python3 -m mypy deepslate
	cd pkg/runtimes/dython && poetry run python3 -m flake8 deepslate
	cd pkg/runtimes/dython && poetry run python3 -m black --check deepslate
	find . -path "./.venv" -prune -o -name "*.py" -exec awk 'length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"; exit 1}' {} \;

clean:
	find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
	find . -type d -name ".mypy_cache" -exec rm -rf {} + 2>/dev/null || true
	find . -type d -name ".pytest_cache" -exec rm -rf {} + 2>/dev/null || true
	find . -type d -name "*.egg-info" -exec rm -rf {} + 2>/dev/null || true
	find . -type d -name "dist" -exec rm -rf {} + 2>/dev/null || true
	find . -type f -name "*.pyc" -delete 2>/dev/null || true

	go clean -testcache
	go clean -cache

up:
	go install github.com/segmentio/golines@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/go-python/gopy@latest
	
	poetry install
	poetry self add poetry-plugin-shell

