APP_NAME := hourglass
GOBUILD := go build

.PHONY: all build-windows build-linux clean

build-windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o bin/$(APP_NAME)-windows-amd64.exe

build-linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(APP_NAME)-linux-amd64

build-macos:
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o bin/$(APP_NAME)-macos-arm64

all: build-windows build-linux build-macos

clean:
	rm -rf bin/$(APP_NAME)*
