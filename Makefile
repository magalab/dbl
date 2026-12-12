GO ?= go
MYGO_VERSION ?= $(shell $(GO) list -m -f '{{.Version}}' github.com/egoist/mygo)
MYGO ?= $(GO) run github.com/egoist/mygo/cmd/mygo@$(MYGO_VERSION)

.PHONY: dev run build package-macos package-windows package-linux doctor mygo-vet fmt test vet

# Run the desktop app in MyGo 1.0 development mode with live reload.
dev:
	CGO_ENABLED=0 $(MYGO) dev

run:
	CGO_ENABLED=0 $(GO) run .

build:
	mkdir -p build
	CGO_ENABLED=0 $(GO) build -o build/dbl .

package-macos:
	CGO_ENABLED=0 $(MYGO) build -platform darwin/arm64 -sign - -skip-notarize

package-windows:
	CGO_ENABLED=0 $(MYGO) build -platform windows/amd64

package-linux:
	CGO_ENABLED=0 $(MYGO) build -platform linux/amd64

doctor:
	CGO_ENABLED=0 $(MYGO) doctor

mygo-vet:
	CGO_ENABLED=0 $(MYGO) vet internal

fmt:
	$(GO) fmt . ./internal/...

test:
	CGO_ENABLED=0 $(GO) test . ./internal/...

vet:
	CGO_ENABLED=0 $(GO) vet . ./internal/...
