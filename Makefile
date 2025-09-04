BINARY := port-watcher
CMD := ./cmd/port-watcher

.PHONY: build run test tidy fmt clean build-darwin-amd64 build-darwin-arm64 package-macos dist-macos

build:
	go build -o bin/$(BINARY) $(CMD)

run:
	go run $(CMD)

test:
	go test ./...

tidy:
	go mod tidy

fmt:
	go fmt ./...

clean:
	rm -rf bin

# --- Packaging ---

build-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build -o bin/$(BINARY)-darwin-amd64 $(CMD)

build-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build -o bin/$(BINARY)-darwin-arm64 $(CMD)

package-macos:
	bash scripts/package_macos.sh

dist-macos:
	# VERSION can be passed in: make dist-macos VERSION=v0.1.0
	VERSION=$${VERSION:-dev}; \
	bash scripts/package_macos.sh; \
	ARCH=$$(uname -m); \
	cd dist && rm -f PortWatcher-$$VERSION-macOS-$$ARCH.zip && zip -yr PortWatcher-$$VERSION-macOS-$$ARCH.zip PortWatcher.app
