.DEFAULT_GOAL := help
.PHONY: records llvm-clang build build-tinygo build-wasm-tinygo build-image-core build-mcu run-mcu flash-mcu release-archives check-reproducible release-notes lint vulncheck build-gui build-debug build-wasm test-wasm test-fuzz build-tests test test-all test-ptr64 test-386 test-go vet vet-gui check-tiers check-file-names check-file-types check-test-names check-inits check-ifaces check-json check-environment check-dependencies dependencies check-recovers check-panic check-assert check-objmodel check-names check-parser check-vmloop check-vmsize check-strhot check-hostseparation generate-hostdefects check-hostdefects check-packagestate check-strhot-gui test-gui generate-objmodel generate-gobindings generate-gidtags check-gidtags generate-hostabi check-hostabi names-csv check build-parser bench-compare clean help

CXEXE := cx
EXE :=
ifeq ($(OS),Windows_NT)
CXEXE := cx.exe
EXE := .exe
endif

# Default build includes cipher, cxos and regexp. Opt out with nocipher,
# nocxos, noregexp. ptr64 switches the VM to 64 bit pointers. netgo and
# osusergo are always on, so net and os/user use their pure Go code and cx
# needs no cgo.
TAGS ?=
override TAGS += netgo osusergo
GUI_TAGS := cxfx

# CORE_LIBRARY_SETS are the system library sets of the cx build cores, one
# core each, cx-core for none and cx-core-file-net for file,net.
CORE_LIBRARY_SETS := none file net osproc file,net file,osproc net,osproc file,net,osproc \
	cipher file,cipher net,cipher osproc,cipher file,net,cipher file,osproc,cipher net,osproc,cipher file,net,osproc,cipher

# The golangci-lint of skycoin/skycoin and skycoin/skywire, and govulncheck.
GOLANGCI_LINT_VERSION := v2.15.0
GOVULNCHECK_VERSION := v1.10.0

# WASM_TESTS are the programs in tests that check-wasm-tests.sh runs on the
# native old loop and on cx.wasm under Node.
WASM_TESTS := issue-665.cx "test-preliminary-strings-a.cx test-preliminary-strings-b.cx" test-preliminary-strings-type.cx test-terminal-screen.cx issue-683-call.cx issue-683-len.cx issue-683-andnot.cx test-const.cx test-const-str.cx "test-const-library.cx test-const-import.cx" test-compile-time-if.cx

# WASM_GO_TESTS are the Go packages whose tests make test-wasm runs as js/wasm
# under Node.
WASM_GO_TESTS := ./t7-cx-command-embedding ./t2-cx-library-cxshell ./t5-cx-library-cxshellopcodes ./t0-cx-core-hostcommand ./t5-cx-library-fileopcodes ./t2-cx-host-hostabilive

# names-csv output file and extra repository paths to scan.
NAMES_CSV ?= bin/names.csv
REPOS ?=

# release-archives writes one archive per RELEASE_PLATFORMS entry, and
# SHA256SUMS, into RELEASE_DIR for the tag VERSION.
VERSION ?=
# RELEASE_TAG_REQUIRED=0 lets make release-archives build a tree that is not a
# clean checkout of the tag VERSION, for the test of the archives.
RELEASE_TAG_REQUIRED ?= 1
RELEASE_DIR ?= bin/release
RELEASE_PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

# GO_RELEASE_TOOLCHAIN is exactly the Go of the go line of go.mod. The release
# builds and check-reproducible run with it as GOTOOLCHAIN, so every builder
# links the same binaries. A toolchain line equal to the go line is what go mod
# tidy removes, and it would only set the lowest Go anyway.
GO_RELEASE_TOOLCHAIN := go$(shell awk '/^go / { print $$2 }' go.mod)

# CORE_BUILD is recipe shell that builds every cx build core into $$coredir,
# with the file suffix $$exe and the go build flags $$goflags.
CORE_BUILD = for set in $(CORE_LIBRARY_SETS); do \
		suffix=$$(echo "-$$set" | sed "s/^-none$$//; s/,/-/g"); \
		tags=$$(echo "$$set" | sed "s/^none$$//; s/[a-z][a-z]*/cxcorelibrary&/g; s/,/ /g"); \
		echo go build $$goflags -tags=\"$(TAGS) cxcore $$tags\" -o $$coredir/cx-core$$suffix$$exe ./t7-cx-command-core; \
		go build $$goflags -tags="$(TAGS) cxcore $$tags" -o $$coredir/cx-core$$suffix$$exe ./t7-cx-command-core || exit 1; \
	done

# CORE_ARCHIVE is the core archive that cx embeds with the cxcoresembedded
# tag, written from the cores of one platform (decision D233). It is not
# committed. CORE_ARCHIVE_WRITER writes it, built for the host.
CORE_ARCHIVE := t8-cx-command-cx/build_cores/build_cores.tar.zst
CORE_ARCHIVE_WRITER := ./bin/corearchivewrite$(EXE)

build: ## Build the cx build cores, cx-core and one per system library set, and cx, which carries them, into ./bin
	go build -o $(CORE_ARCHIVE_WRITER) ./t2-cx-tools-corearchivewrite
	@coredir=./bin; exe=$(EXE); goflags=-ldflags=-s; $(CORE_BUILD)
	$(CORE_ARCHIVE_WRITER) -o $(CORE_ARCHIVE) ./bin
	go build -tags="$(TAGS) cxcoresembedded" -o ./bin/$(CXEXE) .

release-archives: ## Build the archives of release VERSION (a v tag) for RELEASE_PLATFORMS with cgo off, each with one cx that carries the cores of its platform, cx.wasm, cx-core.wasm, cx-core-image.wasm and the wasm_exec files of Go, and SHA256SUMS, into RELEASE_DIR
	@case "$(VERSION)" in v[0-9]*) ;; *) echo "give the tag, as in make release-archives VERSION=v0.9.0"; exit 1 ;; esac
	@test "$(RELEASE_TAG_REQUIRED)" = 0 || git tag --points-at HEAD | grep -qx "$(VERSION)" || { echo "check out the tag $(VERSION) first, cx takes its version from the tag the go command stamps"; exit 1; }
	@test "$(RELEASE_TAG_REQUIRED)" = 0 || test -z "$$(git status --porcelain)" || { echo "commit or remove the changes first, or the go command stamps the version +dirty"; git status --short; exit 1; }
	rm -rf $(RELEASE_DIR)
	GOOS= GOARCH= go build -o $(CORE_ARCHIVE_WRITER) ./t2-cx-tools-corearchivewrite
	@set -e; for platform in $(RELEASE_PLATFORMS); do \
		export GOOS=$${platform%/*} GOARCH=$${platform#*/} CGO_ENABLED=0 GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN); \
		exe=; if test $$GOOS = windows; then exe=.exe; fi; \
		name=cx-$(VERSION)-$$GOOS-$$GOARCH; coredir=$(RELEASE_DIR)/cores-$$GOOS-$$GOARCH; goflags="-trimpath -buildvcs=false -mod=readonly -ldflags=-s"; \
		mkdir -p $$coredir $(RELEASE_DIR)/$$name/bin; \
		$(CORE_BUILD); \
		$(CORE_ARCHIVE_WRITER) -goos $$GOOS -goarch $$GOARCH -o $(CORE_ARCHIVE) $$coredir; \
		rm -r $$coredir; \
		echo go build -trimpath -ldflags=-s -tags=\"$(TAGS) cxcoresembedded\" -o $(RELEASE_DIR)/$$name/bin/cx$$exe .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS) cxcoresembedded" -o $(RELEASE_DIR)/$$name/bin/cx$$exe .; \
		cp LICENSE README.md CHANGELOG.md $(RELEASE_DIR)/$$name/; \
		if test $$GOOS = windows; then (cd $(RELEASE_DIR) && zip -qr $$name.zip $$name); \
		else tar -C $(RELEASE_DIR) -czf $(RELEASE_DIR)/$$name.tar.gz $$name; fi; \
		rm -r $(RELEASE_DIR)/$$name; \
	done
	@set -e; export GOOS=js GOARCH=wasm CGO_ENABLED=0 GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN); \
		echo go build -trimpath -ldflags=-s -tags=\"$(TAGS)\" -o $(RELEASE_DIR)/cx.wasm .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS)" -o $(RELEASE_DIR)/cx.wasm .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS) cxcore" -o $(RELEASE_DIR)/cx-core.wasm ./t7-cx-command-core; \
		go build -trimpath -ldflags=-s -tags="$(TAGS)" -o $(RELEASE_DIR)/cx-core-image.wasm ./t4-cx-command-image; \
		cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" $(RELEASE_DIR)/
	rm -f $(CORE_ARCHIVE)
	cd $(RELEASE_DIR) && sha256sum cx-* cx.wasm wasm_exec.js wasm_exec_node.js > SHA256SUMS && cat SHA256SUMS

check-reproducible: ## Build cx and cx-core for RELEASE_PLATFORMS twice with the release flags and GO_RELEASE_TOOLCHAIN, the second time with an empty build cache, and fail when a binary differs
	GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN) TAGS="$(TAGS)" ./check-reproducible.sh $(RELEASE_PLATFORMS)

release-notes: ## Print the release notes of VERSION, its CHANGELOG.md section or else the Unreleased section, without the entries the CHANGELOG.md of the tag PREVIOUS already had
	@echo "The GUI build of cx (the cxfx tag with sys/gl, sys/glfw and sys/gltext) is not included, since it needs cgo. Build it from source with make build-gui. \`cx build --target=llvm\` needs clang on your machine, see docs/LlvmTarget.md."
	@echo
	@mkdir -p bin; if test -n "$(PREVIOUS)"; then git show "$(PREVIOUS):CHANGELOG.md"; fi > bin/release-notes-previous.txt
	@if test -n "$(PREVIOUS)"; then echo "Changes since $(PREVIOUS)."; echo; fi
	@awk -v version="### $(VERSION)" -v previousfile=bin/release-notes-previous.txt ' \
		BEGIN { while ((getline entry < previousfile) > 0) if (entry ~ /^- /) previous[entry] = 1 } \
		/^### / { inversion = ($$0 == version || index($$0, version " ") == 1); inunreleased = ($$0 == "### Unreleased"); next } \
		/^- / && ($$0 in previous) { next } \
		/^#### / { heading = $$0 "\n\n"; next } \
		/^- / { line = heading $$0 "\n"; heading = "" } \
		!/^- / { line = (heading == "" ? $$0 "\n" : "") } \
		inversion { found = found line } \
		inunreleased { unreleased = unreleased line } \
		END { printf "%s", (found != "" ? found : unreleased) }' CHANGELOG.md
	@rm -f bin/release-notes-previous.txt

build-gui: ## Build cx with the cxfx GL/GLFW/OpenAL package (needs cgo and X11/GL headers)
	go build -tags="$(TAGS) $(GUI_TAGS)" -o ./bin/$(CXEXE) .

build-debug: ## Build cx without optimizations
	go build -gcflags="all=-N -l" -tags="$(TAGS)" -o ./bin/$(CXEXE) .

build-wasm: ## Compile check cx for js/wasm with the default tags, as the playground builds it
	GOOS=js GOARCH=wasm go build -tags="$(TAGS)" -o /dev/null .

# FUZZ_TIME is how long test-fuzz runs each target.
FUZZ_TIME ?= 15s

test-fuzz: ## Give the two lexers and the whole compile random source text for FUZZ_TIME each, which must never make them panic
	go test -run=^$$ -fuzz=^FuzzLexer$$ -fuzztime=$(FUZZ_TIME) ./t5-cx-compiler-partialparsing
	go test -run=^$$ -fuzz=^FuzzLexer$$ -fuzztime=$(FUZZ_TIME) ./t5-cx-compiler-fullparsing
	go test -run=^$$ -fuzz=^FuzzProgramCompile$$ -fuzztime=$(FUZZ_TIME) ./t7-cx-command-embedding

test-wasm: ## Build cx for js/wasm, run the hello world example and the sys/js test under Node and check that the wasm ram disk and localstorage give the file and cx shell results of the native OS backing
	GOOS=js GOARCH=wasm go build -tags="$(TAGS)" -o ./bin/cx.wasm .
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm tests/examples/hello-world.cx | grep -qx "Hello World!"
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=js tests/javascript/test-javascript-library.cx | diff tests/javascript/test-javascript-library.out -
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=clock --executor=old tests/functional/test-host-abi-clock-wait.cx | grep -qx "done"
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=clock --executor=vm tests/functional/test-host-abi-clock-wait.cx | grep -qx "done"
	go build -tags="$(TAGS)" -o ./bin/$(CXEXE) .
	@sandbox=$$(mktemp -d); trap 'rm -rf "$$sandbox"' EXIT; \
	./bin/$(CXEXE) --enable=file --file-system=os --sandbox "$$sandbox" tests/functional/test-file-system-backing.cx > "$$sandbox.os" && \
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=file tests/functional/test-file-system-backing.cx > "$$sandbox.wasm" && \
	diff "$$sandbox.os" "$$sandbox.wasm" && rm -f "$$sandbox.os" "$$sandbox.wasm"
	@sandbox=$$(mktemp -d); trap 'rm -rf "$$sandbox"' EXIT; \
	./bin/$(CXEXE) shell --file-system=os --sandbox "$$sandbox" tests/integration/cxshell-determinism.sh > "$$sandbox.os" && \
	node "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm shell tests/integration/cxshell-determinism.sh > "$$sandbox.wasm" && \
	diff "$$sandbox.os" "$$sandbox.wasm" && rm -f "$$sandbox.os" "$$sandbox.wasm"
	./check-wasm-localstorage.sh ./bin/$(CXEXE) ./bin/cx.wasm
	./check-wasm-tests.sh $(CURDIR)/bin/$(CXEXE) $(CURDIR)/bin/cx.wasm $(WASM_TESTS)
	GOOS=js GOARCH=wasm go test -tags="$(TAGS)" -exec="$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" $(WASM_GO_TESTS)

# The TinyGo targets are opt in, the Go builds stay the default, see
# docs/Microcontrollers.md.
TINYGO ?= tinygo

build-tinygo: ## Build cx and cx-core with TinyGo, ./bin/cx-tinygo and ./bin/cx-core-tinygo (needs tinygo). noasm keeps the amd64 assembly of klauspost/compress, which TinyGo does not link, out of cx
	$(TINYGO) build -tags="$(TAGS) noasm" -o ./bin/cx-tinygo$(EXE) .
	$(TINYGO) build -tags="$(TAGS) cxcore" -o ./bin/cx-core-tinygo$(EXE) ./t7-cx-command-core

build-wasm-tinygo: ## Build cx for js/wasm with TinyGo, ./bin/cx-tinygo.wasm, which runs with the wasm_exec.js of TinyGo
	$(TINYGO) build -target=wasm -tags="$(TAGS) noasm" -o ./bin/cx-tinygo.wasm .

# MCU_TARGET is a TinyGo target, MCU_PROGRAM the program build-mcu,
# run-mcu and flash-mcu embed, MCU_STACK the vm stack it gets and MCU_PORT
# the port flash-mcu writes to, found by TinyGo when empty.
MCU_TARGET ?= cortex-m-qemu
MCU_PROGRAM ?= tests/examples/hello-world.cx
MCU_STACK ?= 16K
MCU_PORT ?=

build-image-core: ## Build cx-core-image, which runs the image cx build --target=image writes, with Go
	go build -tags=cxcore -o ./bin/cx-core-image$(EXE) ./t4-cx-command-image

build-mcu: ## Build MCU_PROGRAM into cx-core-image for the TinyGo target MCU_TARGET, ./bin/cx-mcu-MCU_TARGET.elf
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o t4-cx-command-image/program.cximage
	$(TINYGO) build -target=$(MCU_TARGET) -tags="cxcore cximageembed" -o ./bin/cx-mcu-$(MCU_TARGET).elf ./t4-cx-command-image

run-mcu: ## Run MCU_PROGRAM on vm in the emulator of MCU_TARGET: cortex-m-qemu, riscv-qemu, wasip1, esp32 or esp32c3
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o ./bin/mcu.cximage
	CX_MCU_TARGET=$(MCU_TARGET) TINYGO=$(TINYGO) ./t4-cx-command-image/emulator-run.sh ./bin/mcu.cximage

flash-mcu: ## Flash MCU_PROGRAM in cx-core-image to a board of MCU_TARGET at MCU_PORT, such as xiao-esp32c6
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o t4-cx-command-image/program.cximage
	$(TINYGO) flash -target=$(MCU_TARGET) $(if $(MCU_PORT),-port=$(MCU_PORT)) -tags="cxcore cximageembed cximagemarkers" ./t4-cx-command-image

build-tests: build ## Build the cx program test runner
	go build -o ./bin/cxtest ./t1-cx-tools-programtest

test: build-tests ## Run the stable CX program tests
	./bin/cxtest --cxpath=$(CURDIR)/bin/$(CXEXE) --wdir=./tests --log=fail,stderr --disable-tests=gui,issue

test-all: build-tests ## Run all non-GUI CX program tests, including any marked as known issues
	./bin/cxtest --cxpath=$(CURDIR)/bin/$(CXEXE) --wdir=./tests --log=fail,stderr --disable-tests=gui

test-ptr64: ## Run the stable CX program tests with a ptr64 build
	go build -tags="$(TAGS) ptr64" -o ./bin/cx64$(EXE) .
	go build -o ./bin/cxtest ./t1-cx-tools-programtest
	./bin/cxtest --cxpath=$(CURDIR)/bin/cx64$(EXE) --wdir=./tests --log=fail,stderr --disable-tests=gui,issue

test-386: ## Run the stable CX program tests with a GOARCH=386 build, where the Go int is 32 bits as on TinyGo js/wasm and microcontrollers. Runs on linux/amd64 only, which runs 386 binaries natively
	@case "$$(go env GOHOSTOS)/$$(go env GOHOSTARCH)" in linux/amd64) ;; *) echo "test-386: skipped on $$(go env GOHOSTOS)/$$(go env GOHOSTARCH)"; exit 0;; esac; \
	set -e; \
	GOARCH=386 go build -tags="$(TAGS)" -o ./bin/cx386$(EXE) .; \
	GOARCH=386 go test ./t0-cx-core-hostcommand; \
	go build -o ./bin/cxtest ./t1-cx-tools-programtest; \
	./bin/cxtest --cxpath=$(CURDIR)/bin/cx386$(EXE) --wdir=./tests --log=fail,stderr --disable-tests=gui,issue

# t8-cx-command-cx takes 6 to 9 minutes on the macOS and Windows runners, close to the 10 minute default.
test-go: ## Run the Go unit tests of the cx module, the t0-cx-library-driver module and the t9-cx-command-cxos module
	go test -timeout 20m ./...
	cd t0-cx-library-driver && go test -timeout 20m ./...
	cd t9-cx-command-cxos && go test -timeout 20m ./...

vet: ## go vet with default and ptr64 tags, and gofmt
	go vet ./...
	cd t0-cx-library-driver && go vet ./... && GOOS=js GOARCH=wasm go vet ./...
	cd t9-cx-command-cxos && go vet ./...
	@files=$$(gofmt -l $$(git ls-files '*.go' | grep -v '^vendor/')); test -z "$$files" || { echo "gofmt -l lists: $$files"; exit 1; }
	go vet -tags ptr64 ./t0-cx-core-valuetypes ./t3-cx-core-ast

vet-gui: ## go vet with the cxfx tag (needs cgo and X11/GL/OpenAL headers)
	go vet -tags cxfx ./t5-cx-library-graphics ./t6-cx-library-registry ./t8-cx-command-cx

test-gui: ## Run the cxfx Go tests of t5-cx-library-graphics, build cx with cxfx and run the gui CX program tests, under xvfb-run when DISPLAY is unset (needs cgo, X11/GL/OpenAL headers and a GL driver)
	go test -tags="$(TAGS) $(GUI_TAGS)" ./t5-cx-library-graphics
	go build -tags="$(TAGS) $(GUI_TAGS)" -o ./bin/cx-gui$(EXE) .
	go build -o ./bin/cxtest ./t1-cx-tools-programtest
	$(if $(DISPLAY),,xvfb-run -a) ./bin/cxtest --cxpath=$(CURDIR)/bin/cx-gui$(EXE) --wdir=./tests --log=fail,stderr --enable-tests=gui

lint: ## golangci-lint with .golangci.yml of the cx module, the t0-cx-library-driver module and the t9-cx-command-cxos module, the version the lint job of CI pins
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c .golangci.yml ./...
	cd t0-cx-library-driver && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c ../.golangci.yml ./...
	cd t9-cx-command-cxos && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c ../.golangci.yml --modules-download-mode=readonly ./...

vulncheck: ## govulncheck of the module and the Go standard library
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

llvm-clang: ## Print the clang that cx build --target=llvm and the native form of the execution records use, see docs/LlvmTarget.md
	@command -v "$${CX_CLANG:-clang}" >/dev/null && "$${CX_CLANG:-clang}" --version | head -n 1 || echo "no clang, the native form of the execution records is not run"

dependencies: ## Write docs/dependencies.md, one line per module outside the standard library that cx or a tool imports
	./check-dependencies.sh -w

check-dependencies: ## Check the modules, importers, paths and cgo of docs/dependencies.md and that cx links no cgo package
	./check-dependencies.sh

check-tiers: ## Check the tiers and layers, that core serves more than one system, and that files sit at <dir>/<file>.go
	./check-tiers.sh

check-file-names: ## Check that every Go file of a tier folder is named in lower case words joined by hyphens, see file-names-allowlist.txt
	./check-file-names.sh

check-file-types: ## Check that every Go file of a tier folder declares at most one package level type, see file-types-allowlist.txt
	./check-file-types.sh

check-test-names: ## Check that every Go test of a tier folder is named TestFunctional, TestIntegration or TestUnreachableAssert, see test-names-allowlist.txt and docs/Testing.md
	./check-test-names.sh

check-inits: ## Check that no package outside main has func init(), see init-allowlist.txt
	./check-inits.sh

check-ifaces: ## Check that no interface embeds another interface, see iface-allowlist.txt
	./check-ifaces.sh

check-json: ## Check that no core package imports encoding/json, every package but vendor and t0-cx-tools-*, see skycoin-cx#509
	./check-json.sh

check-environment: ## Check that no library package reads the environment, every package but vendor, tests, t*-cx-command-* and t*-cx-tools-*
	./check-environment.sh

check-recovers: ## Check that no non-vendor code calls recover(, see recover-allowlist.txt
	./check-recovers.sh

check-panic: ## Check that no code outside tests and vendor calls panic(, see panic-allowlist.txt
	./check-panic.sh

check-assert: ## Check that no code outside tests, vendor and the assert package calls an assert, which ends the process, see assert-allowlist.txt
	./check-assert.sh

check-objmodel: ## Check the object model rules of docs/ObjectModel.md and that the generated managers are up to date
	./check-objmodel.sh

check-vmloop: ## Check that the vm loop calls nothing, so the Go inliner inlined its memory accessors
	./check-vmloop.sh

check-vmsize: ## Check that every open VMSIZE code of vmsize-codes.txt marks a variable size field the old loop reads and that the list only shrinks, see docs/IR.md
	./check-vmsize.sh

check-gcreach: ## Check that the vm and IR base stay GC free and every other GC reach has a GCREACH comment, see docs/GarbageCollector.md
	./check-gcreach.sh

check-strhot: ## Check that every string operation on the run path of the old loop has a STRHOT code, see docs/StringsHotPath.md. Checks t5-cx-library-graphics too when the cxfx build compiles
	./check-strhot.sh

check-strhot-gui: ## check-strhot, failing when the cxfx build of t5-cx-library-graphics does not compile (needs cgo and X11/GL/OpenAL headers)
	CX_STRHOT_CXFX=1 ./check-strhot.sh

check-hostseparation: ## Check that every use of the host outside cx-host has a HOST code and that the list only shrinks, see docs/HostSeparation.md
	go run ./t0-cx-tools-hostseparation

generate-hostdefects: ## Regenerate the tables of docs/HostDefects.md from host-codes.txt
	go run ./t0-cx-tools-hostseparation -document

check-hostdefects: ## Check that the tables of docs/HostDefects.md are up to date with host-codes.txt
	go run ./t0-cx-tools-hostseparation -check-document

check-packagestate: ## Check that the core and the runtime get no new package variable with state, see docs/RunState.md
	go run ./t0-cx-tools-packagestate

check-names: ## Check the Go names against the Naming section of AGENTS.md, see naming-rule-exceptions.txt
	go run ./t0-cx-tools-names -check naming-rule-exceptions.txt .

names-csv: ## Write one CSV row per declared Go and CX name to NAMES_CSV, for skycoin-cx and the repositories in REPOS
	mkdir -p $(dir $(NAMES_CSV))
	go run ./t0-cx-tools-names -out $(NAMES_CSV) . $(REPOS)

generate-opcodes: ## Regenerate the opcode and library signature tables and switches from t1-cx-core-opcodetable/opcode-definitions.go and library-function-definitions.go, decisions D21 and D96
	go run ./t2-cx-core-opcodegen -root .

check-opcodes: ## Check that the opcode and library tables and switches are up to date with t1-cx-core-opcodetable/opcode-definitions.go and library-function-definitions.go
	go run ./t2-cx-core-opcodegen -root . -check

generate-gobindings: ## Regenerate the Go standard library bindings of t5-cx-library-gostd from its package-list.txt, see docs/GoStandardLibrary.md
	go run ./t0-cx-tools-gobindings -root .

generate-hostabi: ## Regenerate the struct offsets of t1-cx-core-hostabi and the tables of docs/CxHostAbi.md from CommandDefinitionTable
	go run ./t2-cx-tools-hostabigen

check-hostabi: ## Check that the struct offsets and tables of the host ABI are up to date with CommandDefinitionTable
	go run ./t2-cx-tools-hostabigen -check

generate-gidtags: ## Regenerate the tag constants and name table of t0-cx-core-gidtag from gidtag.Table, see docs/GidVariants.md
	go run ./t1-cx-tools-gidtaggen

check-gidtags: ## Check that t0-cx-core-gidtag/gid-tag-constants_gen.go is up to date with gidtag.Table
	go run ./t1-cx-tools-gidtaggen -check

generate-objmodel: ## Regenerate the Gid, manager and manager test files of t3-cx-core-ast and the site counts of docs/ObjectModel.md
	go run ./t0-cx-tools-objmodelgen -dir t3-cx-core-ast

check: check-tiers check-file-names check-file-types check-test-names llvm-clang check-inits check-ifaces check-names check-parser check-json check-environment check-dependencies check-recovers check-panic check-assert check-objmodel check-gidtags check-hostabi check-opcodes check-gcreach check-vmloop check-vmsize check-strhot check-hostseparation check-hostdefects check-packagestate vet test-go test test-ptr64 test-386 ## tier, file name, one type per file, init, interface, naming, JSON, environment, recover, panic, assert, object model, opcode table, GC reach, vm loop, STRHOT and HOST checks, vet, Go tests and CX program tests (default, ptr64 and 386)

bench-compare: ## Time the t0-cx-tools-benchmarks/compare programs in cx and Go (needs taskset, and clang for cx native)
	go build -tags="$(TAGS)" -o ./bin/$(CXEXE) .
	go build -tags="$(TAGS) cxopcount" -o ./bin/cx-opcount$(EXE) .
	./t0-cx-tools-benchmarks/compare/run.sh

records: ## Write tests/execution-records.txt from the old loop, see docs/ExecutionRecords.md. Review the diff before committing it
	CX_EXECUTION_RECORDS_WRITE=1 go test -count=1 -run '^TestIntegrationExecutionRecords$$' ./t8-cx-command-cx

check-parser: ## Check that the CX parsers are what make build-parser writes from the .y grammars
	./check-parser.sh

# A hand-written parser is planned to compare with these and replace goyacc,
# see https://github.com/skycoin/skycoin-cx/issues/795.
build-parser: ## Regenerate the CX parsers from the .y grammars
	mkdir -p bin
	go tool goyacc -o t5-cx-compiler-partialparsing/partial-parser-yacc.go -v bin/goyacc.output t5-cx-compiler-partialparsing/cxpartialparsing.y
	go tool goyacc -o t5-cx-compiler-fullparsing/full-parser-yacc.go -v bin/goyacc.output t5-cx-compiler-fullparsing/parsingcompletor.y
	gofmt -w t5-cx-compiler-partialparsing t5-cx-compiler-fullparsing

clean: ## Remove binaries
	rm -rf ./bin

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-14s\033[0m %s\n", $$1, $$2}'
