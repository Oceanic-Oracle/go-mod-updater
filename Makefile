PHONY: build build-win lint

build:
	go build -o ./dist/mod-updater ./cmd/go-mod-updater

build-win:
	go build -o ./dist/mod-updater.exe ./cmd/go-mod-updater

test:
	go test -v ./internal/infra/checker/...
	go test -v ./internal/infra/git/...

clean:
	rm -rf ./dist

lint:
	go run ./tools/lint.go