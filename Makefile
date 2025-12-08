.PHONY: test fmt lint clean up libdpsl pypiwheel publish checkcgogensync

DYTHON_DIR = pkg/runtimes/dython

test: libdpsl
	go test ./... | grep -v "no test files"

	$(call cd_uv, pytest deepslate/tests)

pypiwheel: libdpsl
	rm -rf dist/ build/ *.egg-info
	uv run python3 -m build --wheel

libdpsl:
ifeq ($(shell uname),Darwin)
	$(call build_libdpsl, $(GOARCH), $(CLANG_ARCH))
	$(call build_py_ext_darwin, $(CLANG_ARCH))
else
	$(call build_libdpsl, $(GOARCH))
	$(call build_py_ext_linux)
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
# args: (1) optional goarch (amd64 or arm64), (2) optional clang arch (x86_64 or arm64)
# -buildmode=c-archive: produce a c archive (.a) file
# -ldflags="-s -w": strip debug info (-s) and dwarf symbol table (-w)
# CGO_CFLAGS/CGO_LDFLAGS: pass target triple to clang for cross-compilation
define build_libdpsl
	CGO_ENABLED=1 \
	$(call optional_concat,GOARCH=,$(1)) \
	$(if $(strip $(2)),CC=clang,) \
	$(call optional_concat,CGO_CFLAGS="-target ,$(call clang_target,$(2))") \
	$(call optional_concat,CGO_LDFLAGS="-target ,$(call clang_target,$(2))") \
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
# args: (1) optional arch (arm64 or x86_64), use CLANG_ARCH env var
# -arch: target architecture, passed to clang if provided
# -fuse-ld=lld: use lld linker instead of ld
# -shared: produce a shared library
# -fPIC: generate position-independent code
# -O3: optimization level
# -framework Security: link macos security framework (required by go runtime)
# -lresolv: link resolver library (required by go runtime)
# -Wl,-x: strip local symbols from output
# -Wl,-dead_strip: remove unreferenced code
define build_py_ext_darwin
	clang $(call optional,-target,$(call clang_target,$(1))) -fuse-ld=lld -shared -fPIC -O3 \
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
# -shared: produce a shared library
# -fPIC: generate position-independent code
# -O3: optimization level
# -lpthread: link pthread library (required by go runtime)
# -Wl,--strip-all: strip all symbols from output
# -Wl,--gc-sections: remove unreferenced code sections
define build_py_ext_linux
	clang -shared -fPIC -O3 \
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


# helper to conditionally add a flag if value is present
# args: (1) flag name, (2) value
define optional
$(if $(strip $(2)),$(1) $(strip $(2)),)
endef

# helper to conditionally add a flag with value concatenated (no space)
# args: (1) prefix, (2) value
define optional_concat
$(if $(strip $(2)),$(1)$(strip $(2)),)
endef

# convert clang arch (arm64/x86_64) to target triple for darwin
# args: (1) arch
define clang_target
$(if $(strip $(1)),$(strip $(1))-apple-darwin,)
endef