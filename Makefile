GO ?= $(shell if [ -x "$(HOME)/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go" ]; then echo "$(HOME)/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go"; else echo "go"; fi)
export CGO_ENABLED = 0
LDFLAGS = -s -w -X github.com/egoist/mygo.production=1
LDFLAGS += -X github.com/egoist/mygo.packageName=Silkpane -X github.com/egoist/mygo.packageIdentifier=com.lgqfhwy.silkpane
TARGET_OS ?= $(shell GOTOOLCHAIN=auto $(GO) env GOOS)
TARGET_ARCH ?= $(shell GOTOOLCHAIN=auto $(GO) env GOARCH)
# Keep the compiler's default inlining, allocation and GC settings on all targets.
TAGS_darwin = ,silkpane_native_pdf
RELEASE_LIMIT = 20000000

define release
GOOS=$(1) GOARCH=$(2) CGO_ENABLED=0 GOTOOLCHAIN=auto $(GO) build -trimpath -tags mygo_noinspector,mygo_nowebview$(TAGS_$(1)) -ldflags="$(LDFLAGS)" -o $(3) ./cmd/silkpane
@test "$$(wc -c < $(3))" -lt $(RELEASE_LIMIT) || { echo "$(3) must be smaller than $(RELEASE_LIMIT) bytes"; exit 1; }
endef

.PHONY: build run test bench vet cross clean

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

clean:
	rm -rf ./silkpane dist/
