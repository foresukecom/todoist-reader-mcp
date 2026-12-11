# ビルドガイド

このドキュメントでは、Todoist Reader MCPサーバーをビルドする方法を説明します。

## 必要要件

- Go 1.21以上
- make (オプション、便利なため推奨)

## Makefileを使ったビルド（推奨）

### すべてのコマンド一覧

```bash
make help
```

以下のコマンドが利用可能です:

### macOS (Apple Silicon) 用にビルド

```bash
make build-darwin
```

これにより `todoist-reader-mcp-darwin-arm64` バイナリが作成されます。

### Linux用にビルド

```bash
make build-linux
```

これにより `todoist-reader-mcp-linux-amd64` バイナリが作成されます。

### 現在のプラットフォーム用にビルド

```bash
make build
```

これにより `todoist-reader-mcp` バイナリが作成されます。

### すべてのプラットフォーム用にビルド

```bash
make build-all
```

macOSとLinux両方のバイナリを一度にビルドします。

### ビルド成果物の削除

```bash
make clean
```

すべてのビルドされたバイナリを削除します。

### 依存関係のインストール

```bash
make install
```

Go modulesの依存関係をダウンロードします。

### テストの実行

```bash
make test
```

プロジェクトのすべてのテストを実行します。

### 開発用サーバーの起動

```bash
make run
```

設定ファイル `config.toml` が存在する場合、ローカルでサーバーを起動します。

## 手動ビルド（Makefileなし）

### macOS (Apple Silicon) 用

```bash
GOOS=darwin GOARCH=arm64 go build -o todoist-reader-mcp-darwin-arm64 ./cmd/server
```

### macOS (Intel) 用

```bash
GOOS=darwin GOARCH=amd64 go build -o todoist-reader-mcp-darwin-amd64 ./cmd/server
```

### Linux (amd64) 用

```bash
GOOS=linux GOARCH=amd64 go build -o todoist-reader-mcp-linux-amd64 ./cmd/server
```

### Windows (amd64) 用

```bash
GOOS=windows GOARCH=amd64 go build -o todoist-reader-mcp-windows-amd64.exe ./cmd/server
```

### 現在のプラットフォーム用

```bash
go build -o todoist-reader-mcp ./cmd/server
```

## クロスコンパイル

Goはクロスコンパイルをサポートしているため、Linuxマシン上でmacOS用のバイナリをビルドしたり、その逆も可能です。

利用可能なプラットフォームとアーキテクチャの組み合わせ:

```bash
go tool dist list
```

## ビルドの最適化

### リリースビルド（最小サイズ）

```bash
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o todoist-reader-mcp-darwin-arm64 ./cmd/server
```

`-ldflags="-s -w"` オプションでデバッグ情報を削除し、バイナリサイズを削減します。

### 静的リンクビルド

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o todoist-reader-mcp-linux-amd64 ./cmd/server
```

`CGO_ENABLED=0` で静的リンクされたバイナリを作成します（依存関係なしで実行可能）。

## Nix + direnv での開発

開発環境は Nix flake と direnv で用意します。[Nix](https://nixos.org/)（flakes を有効化）と
[direnv](https://direnv.net/) を入れたうえで、リポジトリ直下で一度だけ次を実行してください。
以降はディレクトリに入るだけで Go と開発ツール（gopls・golangci-lint など）が使えます。

```bash
direnv allow   # direnv を使わない場合は nix develop
```

コンテナではなく手元の OS で動くので、macOS 上で `make build` すればそのまま macOS 用のバイナリができます。
VS Code では [direnv 拡張](https://marketplace.visualstudio.com/items?itemName=mkhl.direnv)を入れると、エディタからも同じ Go を使えます。

## トラブルシューティング

### "permission denied" エラー

ビルド後のバイナリに実行権限を付与:

```bash
chmod +x todoist-reader-mcp-darwin-arm64
```

### 依存関係のエラー

依存関係を再インストール:

```bash
make clean
make install
make build-darwin
```

または:

```bash
go clean -modcache
go mod download
go build -o todoist-reader-mcp-darwin-arm64 ./cmd/server
```

### macOS Gatekeeperの警告

macOSで初めて実行する際に警告が表示される場合:

1. システム設定 → プライバシーとセキュリティ
2. 「このまま許可」をクリック

または、コマンドラインで:

```bash
xattr -d com.apple.quarantine todoist-reader-mcp-darwin-arm64
```

## 継続的インテグレーション (CI)

GitHub Actionsなどで自動ビルドする場合の例:

```yaml
- name: Build for macOS
  run: make build-darwin

- name: Build for Linux
  run: make build-linux
```

## 次のステップ

ビルドが完了したら:

1. [CLAUDE_DESKTOP_SETUP.md](CLAUDE_DESKTOP_SETUP.md) を参照してClaude Desktopに設定
2. [USAGE.md](USAGE.md) を参照して使い方を確認
