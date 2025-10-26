.PHONY: build build-darwin build-linux build-all clean test help

# バイナリ名
BINARY_NAME=todoist-reader-mcp
BINARY_DARWIN=$(BINARY_NAME)-darwin-arm64
BINARY_LINUX=$(BINARY_NAME)-linux-amd64

# ビルドターゲット
CMD_PATH=./cmd/server

# デフォルトターゲット
.DEFAULT_GOAL := help

## help: このヘルプメッセージを表示
help:
	@echo "利用可能なコマンド:"
	@echo "  make build        - 現在のプラットフォーム用にビルド"
	@echo "  make build-darwin - macOS (Apple Silicon) 用にビルド"
	@echo "  make build-linux  - Linux (amd64) 用にビルド"
	@echo "  make build-all    - すべてのプラットフォーム用にビルド"
	@echo "  make clean        - ビルド成果物を削除"
	@echo "  make test         - テストを実行"
	@echo "  make install      - 依存関係をインストール"

## build: 現在のプラットフォーム用にビルド
build:
	@echo "現在のプラットフォーム用にビルド中..."
	go build -o $(BINARY_NAME) $(CMD_PATH)
	@echo "ビルド完了: $(BINARY_NAME)"

## build-darwin: macOS (Apple Silicon) 用にビルド
build-darwin:
	@echo "macOS (Apple Silicon) 用にビルド中..."
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_DARWIN) $(CMD_PATH)
	@echo "ビルド完了: $(BINARY_DARWIN)"

## build-linux: Linux (amd64) 用にビルド
build-linux:
	@echo "Linux (amd64) 用にビルド中..."
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_LINUX) $(CMD_PATH)
	@echo "ビルド完了: $(BINARY_LINUX)"

## build-all: すべてのプラットフォーム用にビルド
build-all: build-darwin build-linux
	@echo "すべてのプラットフォーム用のビルドが完了しました"

## clean: ビルド成果物を削除
clean:
	@echo "ビルド成果物を削除中..."
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_DARWIN)
	rm -f $(BINARY_LINUX)
	@echo "削除完了"

## test: テストを実行
test:
	@echo "テストを実行中..."
	go test -v ./...

## install: 依存関係をインストール
install:
	@echo "依存関係をインストール中..."
	go mod download
	@echo "インストール完了"

## run: サーバーをローカルで実行 (開発用)
run:
	@echo "サーバーを起動中..."
	@if [ ! -f config.toml ]; then \
		echo "エラー: config.toml が見つかりません"; \
		echo "config.example.toml をコピーして config.toml を作成してください"; \
		exit 1; \
	fi
	go run $(CMD_PATH)
