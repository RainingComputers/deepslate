.PHONY: test fmt lint clean up libdpsl pypiwheel publish checkcgogensync cloc clocincludetests

DYTHON_DIR = pkg/runtimes/dython

test: libdpsl
	go test ./... | grep -v "no test files"

	$(call cd_uv, pytest deepslate/tests)

pypiwheel: libdpsl
	rm -rf dist/ build/ *.egg-info
	uv run python3 -m build --wheel

libdpsl:
ifeq ($(shell uname),Darwin)
	$(call build_libdpsl, $(GOARCH), $(CLANG_ARCH), apple-darwin)
	$(call build_py_ext_darwin, $(CLANG_ARCH))
else
	$(call build_libdpsl, $(GOARCH), $(CLANG_ARCH), linux-gnu)
	$(call build_py_ext_linux, $(CLANG_ARCH))
endif

fmt:
	gofmt -w .
	goimports -w .
	golines --max-len=90 --tab-len=4 -w .

	$(call cd_uv, black deepslate)

	npx prettier --write .

lint:
	go vet ./...
	$(call check_line_length, *.go, *transpiler_test.go)

	$(call check_libdpsl_py_ext_c)
	$(call cd_uv, mypy deepslate)
	$(call cd_uv, flake8 deepslate)
	$(call cd_uv, black --check deepslate)
	$(call cd_uv, mypy ../../../setup.py)
	$(call cd_uv, flake8 ../../../setup.py)
	$(call cd_uv, black --check ../../../setup.py)
	$(call check_line_length, *.py)

	npx prettier --check .

	$(call lint_bnf)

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
	npm i

	uv sync

	$(call write_include_settings)

checkcgogensync:
	$(call check_libdpsl_header)

cloc:
	scc --not-match='test_.*\.py$$|.*_test\.go$$' $(DIR)

clocincludetests:
	scc $(DIR)

# run a python module in the dython directory using uv
define cd_uv
	cd $(DYTHON_DIR) && uv run python3 -m $(strip $(1))
endef

# check that lines in files matching a pattern do not exceed 90 columns
# args: (1) file pattern, (2) optional exclude pattern
define check_line_length
	@violations=$$( \
		find . \
			-path "./.venv" -prune -o \
			-path "./node_modules" -prune -o \
			-name "$(strip $(1))" \
			$(if $(2),! -name "$(strip $(2))",) \
			-exec awk ' \
				{gsub(/\t/, "    ")} \
				/json:"/ {next} \
				length > 90 {print FILENAME ":" FNR ": line exceeds 90 columns"} \
			' {} + \
	); \
	if [ -n "$$violations" ]; then \
		echo "$$violations"; \
		exit 1; \
	fi
endef

# remove directories matching given patterns, excluding .venv
define py_rm_dirs
	$(foreach dir, $1 $2 $3 $4 $5, $(if $(strip $(dir)), \
		find . -path "./.venv" -prune -o -type d -name "$(strip $(dir))" \
		-exec rm -rf {} +; \
	))
endef

# remove files matching given patterns, excluding .venv
define py_rm_files
	$(foreach file, $1 $2 $3 $4 $5, $(if $(strip $(file)), \
		find . -path "./.venv" -prune -o -type f -name "$(strip $(file))" \
		-exec rm -f {} +; \
	))
endef

# build the go static library with cgo enabled
# args: (1) optional goarch (amd64 or arm64)
#       (2) optional clang arch (aarch64, x86_64, or arm64)
#       (3) optional target os suffix (linux-gnu or apple-darwin)
# -buildmode=c-archive: produce a c archive (.a) file
# -ldflags="-s -w": strip debug info (-s) and dwarf symbol table (-w)
define build_libdpsl
	CC=clang \
	CGO_ENABLED=1 \
	$(if $(strip $(1)),GOARCH=$(strip $(1)),) \
	$(if $(strip $(2)),CGO_CFLAGS="-target $(strip $(2))-$(strip $(3))",) \
	$(if $(strip $(2)),CGO_LDFLAGS="-target $(strip $(2))-$(strip $(3))",) \
	go build \
		-buildmode=c-archive \
		-ldflags="-s -w" \
		-o pkg/libdpsl/libdpsl.a \
		./pkg/libdpsl/
endef

# check that libdpsl.h is in sync with the go source
define check_libdpsl_header
	@if [ -n "$$(git diff --name-only pkg/libdpsl/libdpsl.h)" ]; then \
		echo "pkg/libdpsl/libdpsl.h is out of sync with libdpsl.go, run 'make libdpsl'"; \
		exit 1; \
	fi
endef

# check syntax of the python extension c file
define check_libdpsl_py_ext_c
	@clang -fsyntax-only \
		-I pkg/libdpsl \
		$$(python3-config --cflags) \
		$(DYTHON_DIR)/deepslate/libdpsl.c
endef

# build the python extension shared library for macos
# args: (1) optional clang arch (arm64 or x86_64)
# -target: target triple for cross-compilation
# -fuse-ld=lld: use lld linker instead of ld
# -shared: produce a shared library
# -fPIC: generate position-independent code
# -O3: optimization level
# -framework Security: link macos security framework (required by go runtime)
# -lresolv: link resolver library (required by go runtime)
# -Wl,-x: strip local symbols from output
# -Wl,-dead_strip: remove unreferenced code
define build_py_ext_darwin
	clang $(if $(strip $(1)),-target $(strip $(1))-apple-darwin,) -fuse-ld=lld -shared -fPIC -O3 \
		-I pkg/libdpsl \
		$$(python3-config --cflags) \
		$(DYTHON_DIR)/deepslate/libdpsl.c \
		pkg/libdpsl/libdpsl.a \
		$$(python3-config --embed --ldflags) \
		-framework Security \
		-lresolv \
		-Wl,-x \
		-Wl,-dead_strip \
		-o $(DYTHON_DIR)/deepslate/libdpsl.so

	strip -x $(DYTHON_DIR)/deepslate/libdpsl.so
endef


# build the python extension shared library for linux
# args: (1) optional clang arch (aarch64 or x86_64)
# -target: target triple for cross-compilation
# -shared: produce a shared library
# -fPIC: generate position-independent code
# -O3: optimization level
# -lpthread: link pthread library (required by go runtime)
# -Wl,--strip-all: strip all symbols from output
# -Wl,--gc-sections: remove unreferenced code sections
define build_py_ext_linux
	clang $(if $(strip $(1)),-target $(strip $(1))-linux-gnu,) -shared -fPIC -O3 \
		-I pkg/libdpsl \
		$$(python3-config --cflags) \
		$(DYTHON_DIR)/deepslate/libdpsl.c \
		pkg/libdpsl/libdpsl.a \
		$$(python3-config --embed --ldflags) \
		-lpthread \
		-Wl,--strip-all \
		-Wl,--gc-sections \
		-o $(DYTHON_DIR)/deepslate/libdpsl.so
endef

# generate vscode c/c++ include settings with python include path
define write_include_settings
	python3 -c 'import sysconfig; print("{\"configurations\": [{\"name\": \"Linux\", \"includePath\": [\"$${workspaceFolder}/pkg/libdpsl\", \"" + sysconfig.get_path("include") + "\"]}], \"version\": 4}")' > .vscode/c_cpp_properties.json
endef

# lint bnf grammar files using grammkit
define lint_bnf
	find . -name '*.bnf' -exec npx grammkit {} -o /dev/null \;
endef