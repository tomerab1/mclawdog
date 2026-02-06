UI_DIR := $(HOME)/.mclawdog/ui

run_server:
	go run ./cmd/server

check_health:
	curl localhost:8000/api/v1/healtz | jq .

build_server:
	go build -o bin/mclawdog-server ./cmd/server

build_cli:
	go build -o bin/mclg ./cmd/cli

build_ui:
	cd ../ui && npm run build
	mkdir -p $(UI_DIR)
	rm -rf $(UI_DIR)/*
	cp -r ../ui/dist/* $(UI_DIR)/

build: build_ui build_server build_cli

install: build
	cp bin/mclg /usr/local/bin/mclg
	cp bin/mclawdog-server /usr/local/bin/mclawdog-server
