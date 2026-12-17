GO ?= $(shell if [ -x "$(HOME)/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go" ]; then echo "$(HOME)/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go"; else echo "go"; fi)
export CGO_ENABLED = 0
LDFLAGS = -s -w -X github.com/egoist/mygo.production=1
LDFLAGS += -X github.com/egoist/mygo.packageName=Silkpane -X github.com/egoist/mygo.packageIdentifier=com.lgqfhwy.silkpane
TARGET_OS ?= $(shell GOTOOLCHAIN=auto $(GO) env GOOS)
TARGET_ARCH ?= $(shell GOTOOLCHAIN=auto $(GO) env GOARCH)
# Bound code growth from the UI, document engines and their dependencies.
# The Intel macOS build also needs compact runtime code and tighter alignment.
COMPACT = -gcflags=all=-l
COMPILE_darwin_arm64 = $(COMPACT) -gcflags=runtime=
# On the two largest targets use compact symbol names and the standard library's pure-Go
# algorithms. The offline desktop client does not use net/http's HTTP/2 stack.
# Avoid a second, stack-allocation path for variable-length slices on these targets.
# A hashed Go shape name takes 64 hex digits. Keep shorter names as written.
SMALL_X86 = -l -d=maxshapelen=64,variablemakethreshold=0
TAGS_darwin_arm64 = ,silkpane_native_pdf
TAGS_darwin_amd64 = ,purego,nethttpomithttp2,silkpane_native_pdf
TAGS_windows_amd64 = ,purego,nethttpomithttp2
# Hoisting loop invariants adds about 12 KB to the Intel Mac executable with Go 1.27.
COMPILE_darwin_amd64 = -gcflags='all=$(SMALL_X86),ssa/loop_invariant/off'
COMPILE_windows_amd64 = -gcflags='all=$(SMALL_X86)'
# Share the runtime allocation paths on Intel releases to fit the single-binary budget.
# The Intel Mac release uses the smaller classic Go garbage collector.
ENV_darwin_amd64 = GOEXPERIMENT=nosizespecializedmalloc,nogreenteagc
ENV_windows_amd64 = GOEXPERIMENT=nosizespecializedmalloc
COMPILE_linux = $(COMPACT) -gcflags=runtime=
COMPILE_windows = $(COMPACT)
LINK_darwin_amd64 = -funcalign=1
LINK_windows = -funcalign=1

define release
$(ENV_$(1)_$(2)) GOOS=$(1) GOARCH=$(2) CGO_ENABLED=0 GOTOOLCHAIN=auto $(GO) build -trimpath -tags mygo_noinspector,mygo_nowebview$(TAGS_$(1)_$(2)) $(COMPILE_$(1)) $(COMPILE_$(1)_$(2)) -ldflags="$(strip $(LDFLAGS) $(LINK_$(1)) $(LINK_$(1)_$(2)))" -o $(3) ./cmd/silkpane
@test "$$(wc -c < $(3))" -lt 15000000 || { echo "$(3) exceeds the 15 MB release budget"; exit 1; }
endef

.PHONY: build run test bench vet cross package clean

build:
	$(call release,$(TARGET_OS),$(TARGET_ARCH),./silkpane)
	@ls -lh ./silkpane

run: build
	./silkpane

test:
	GOTOOLCHAIN=auto $(GO) test -count=1 -v ./internal/...

bench:
	GOTOOLCHAIN=auto $(GO) test -bench=. -benchmem ./internal/...

vet:
	GOTOOLCHAIN=auto $(GO) vet ./...

cross:
	mkdir -p dist
	$(call release,darwin,arm64,dist/silkpane-darwin-arm64)
	$(call release,darwin,amd64,dist/silkpane-darwin-amd64)
	$(call release,linux,amd64,dist/silkpane-linux-amd64)
	$(call release,linux,arm64,dist/silkpane-linux-arm64)
	$(call release,windows,amd64,dist/silkpane-windows-amd64.exe)
	$(call release,windows,arm64,dist/silkpane-windows-arm64.exe)
	@ls -lh dist/

package: cross
	python3 scripts/package-release.py "$(GO)"

clean:
	rm -rf ./silkpane dist/
