.PHONY: test check sync sync-offline upgrade-mygo

test:
	CGO_ENABLED=0 go test -v ./...

check:
	CGO_ENABLED=0 go test -count=1 ./...
	CGO_ENABLED=0 go build ./...
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
	go tool mygo vet .

sync:
	go run ./cmd/litekit-sync

sync-offline:
	go run ./cmd/litekit-sync -offline

# Example: make upgrade-mygo VER=v1.0.0-beta.14
upgrade-mygo:
	@test -n "$(VER)" || (echo "Usage: make upgrade-mygo VER=v1.0.0-beta.14" && exit 1)
	go get github.com/egoist/mygo@$(VER)
	go mod tidy
	go run ./cmd/litekit-sync
	$(MAKE) check
