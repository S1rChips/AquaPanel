APP      := aquapanel
PKG      := github.com/aquapanel/aquapanel
VERSION  ?= $(shell git describe --tags --always 2>/dev/null || echo "1.0.0")
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE     ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)
GO       ?= go
GOFLAGS  := -trimpath -ldflags="$(LDFLAGS)"
WEB_DIR  := web/dist

.PHONY: all build build-all release frontend backend test clean deps tidy fmt vet

all: frontend backend

deps:
	$(GO) mod download

tidy:
	$(GO) mod tidy

frontend:
	cd web && npm install && npm run build

backend:
	$(GO) build $(GOFLAGS) -o build/$(APP) ./cmd/aquapanel

build: frontend backend

build-all: frontend
	mkdir -p build
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o build/$(APP)-linux-amd64 ./cmd/aquapanel
	GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -o build/$(APP)-linux-arm64 ./cmd/aquapanel

release: build-all
	mkdir -p release
	cp build/$(APP)-linux-amd64 release/
	cp build/$(APP)-linux-arm64 release/
	cp -r scripts/install release/
	cp README.md release/ 2>/dev/null || true
	cp LICENSE release/ 2>/dev/null || true
	tar -czf release/$(APP)-$(VERSION)-linux-amd64.tar.gz -C release $(APP)-linux-amd64 install README.md LICENSE 2>/dev/null || true
	tar -czf release/$(APP)-$(VERSION)-linux-arm64.tar.gz -C release $(APP)-linux-arm64 install README.md LICENSE 2>/dev/null || true

test:
	$(GO) test ./... -count=1

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf build release web/dist web/node_modules
