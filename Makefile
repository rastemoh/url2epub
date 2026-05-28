BIN := url2epub
PKG := ./cmd/url2epub

.PHONY: build test e2e install clean release

build:
	go build -o $(BIN) $(PKG)

test:
	go test ./...

e2e:
	go test -tags=e2e ./...

install:
	go install $(PKG)

clean:
	rm -rf dist/ $(BIN) $(BIN)-*

release:
	mkdir -p dist
	GOOS=darwin  GOARCH=amd64  go build -o dist/$(BIN)-darwin-amd64  $(PKG)
	GOOS=darwin  GOARCH=arm64  go build -o dist/$(BIN)-darwin-arm64  $(PKG)
	GOOS=linux   GOARCH=amd64  go build -o dist/$(BIN)-linux-amd64   $(PKG)
	GOOS=linux   GOARCH=arm64  go build -o dist/$(BIN)-linux-arm64   $(PKG)
	GOOS=windows GOARCH=amd64  go build -o dist/$(BIN)-windows-amd64.exe $(PKG)
