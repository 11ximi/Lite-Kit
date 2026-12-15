.PHONY: test check sync sync-offline upgrade-mygo link-skills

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

# Symlink this repo's live-updated skills into Claude Code and Pi (Antigravity uses ~/.gemini/config/skills.json)
link-skills:
	mkdir -p $(HOME)/.claude/skills $(HOME)/.pi/agent/skills
	ln -sfn $(CURDIR)/.agents/skills/mygo-native-ui $(HOME)/.claude/skills/mygo-native-ui
	ln -sfn $(CURDIR)/.agents/skills/mygo-native-ui $(HOME)/.pi/agent/skills/mygo-native-ui
	@echo "Linked mygo-native-ui skill for Claude Code and Pi -> $(CURDIR)/.agents/skills/mygo-native-ui"
