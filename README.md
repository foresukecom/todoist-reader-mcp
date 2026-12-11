# todoist-reader-mcp

Todoistで「後で読む」記事を管理するためのModel Context Protocol (MCP) サーバーです。Goで構築されており、ClaudeなどのAIアシスタントが自然言語でTodoistの読書リストと対話できるようにします。

Pocketから移行する方や、AIアシスタントを使って読書リストを管理したい方に最適です。

[English](README.en.md) | 日本語

## 機能

### 基本的な記事管理
- 📝 **記事の追加** - URLをメタデータ付きでTodoistの読書リストに保存
- 📋 **記事の一覧表示** - フィルタリングや検索機能付きで記事を取得
- ✅ **既読マーク** - 読み終わった記事を完了にする
- 🗑️ **記事の削除** - 不要な記事を削除
- 🔍 **検索** - キーワード、タグ、日付で記事を検索

### 整理と分析
- 🏷️ **タグ管理** - ラベルの追加、削除、フィルタリング
- 📊 **統計情報** - 読書習慣のインサイト（未読数、期限切れ記事数など）
- ⏰ **優先度管理** - 記事の優先度を設定・更新
- 📝 **メモ** - 記事にコメントやメモを追加
- 📦 **一括操作** - 古い記事のアーカイブ、タグの一括更新

### 高度な機能
- 🎯 **スマート優先順位付け** - AIによる記事の優先度提案
- 📈 **読書分析** - 読書パターンと生産性の追跡
- 🔗 **URL抽出** - タスクからURLを自動抽出・検証

## 必要要件

- Go 1.21以上（Nix を使う場合は `direnv allow` か `nix develop` で用意できます。詳しくは [BUILD.md](BUILD.md)）
- Todoistアカウント
- Todoist APIトークン（[ここから取得](https://todoist.com/prefs/integrations)）
- Claude DesktopまたはMCP互換クライアント

## インストール

### 方法1: Makefileを使ったビルド（推奨）
```bash
# リポジトリをクローン
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# 依存関係をインストール
make install

# macOS (Apple Silicon) 用にビルド
make build-darwin

# または、すべてのプラットフォーム用にビルド
make build-all

# PATHの通ったディレクトリに移動（任意）
sudo mv todoist-reader-mcp-darwin-arm64 /usr/local/bin/todoist-reader-mcp
```

### 方法2: 手動ビルド
```bash
# リポジトリをクローン
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# サーバーをビルド (macOS Apple Silicon用)
GOOS=darwin GOARCH=arm64 go build -o todoist-reader-mcp ./cmd/server

# PATHの通ったディレクトリに移動（任意）
sudo mv todoist-reader-mcp /usr/local/bin/
```

### 方法3: go installでインストール
```bash
go install github.com/foresukecom/todoist-reader-mcp/cmd/server@latest
```

詳細なビルド方法については [BUILD.md](BUILD.md) を参照してください。

## 設定

### Todoist APIトークンの取得

1. [Todoist 設定 → 連携機能](https://todoist.com/prefs/integrations)にアクセス
2. 「開発者」セクションまでスクロール
3. APIトークンをコピー

### Claude Desktopの設定

Claude Desktopの設定ファイルに以下を追加してください：

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`  
**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`  
**Linux**: `~/.config/Claude/claude_desktop_config.json`
```json
{
  "mcpServers": {
    "todoist-reader": {
      "command": "/usr/local/bin/todoist-reader-mcp",
      "env": {
        "TODOIST_API_TOKEN": "your_api_token_here",
        "TODOIST_PROJECT_ID": "your_reading_list_project_id"
      }
    }
  }
}
```

**注意**: ソースからビルドしてバイナリを移動していない場合は、ビルドした場所へのフルパスを使用してください。

### プロジェクトIDの取得

読書リストのプロジェクトIDを見つける方法：

1. WebブラウザでTodoistを開く
2. 読書リスト用のプロジェクトに移動
3. URLを確認: `https://todoist.com/app/project/1234567890`
4. 末尾の数字がプロジェクトID

または、すべてのプロジェクトを対象にする場合は`TODOIST_PROJECT_ID`を空にしておきます。

## 使い方

設定が完了したら、Claude Desktopを再起動してください。Todoistの読書リストと自然に対話できるようになります：

### 対話例
```
ユーザー: 「未読の記事を表示して」
Claude: [get_articlesツールを使って読書リストを取得]

ユーザー: 「この記事を読書リストに追加: https://example.com/article」
Claude: [add_articleツールを使ってURLを保存]

ユーザー: 「Go言語に関する記事を既読にして」
Claude: [mark_article_readツールを使ってタスクを完了]

ユーザー: 「30日以上前の記事をすべてアーカイブして」
Claude: [archive_old_articlesツールを使用]

ユーザー: 「読書の統計情報を教えて」
Claude: [get_article_statisticsツールでインサイトを表示]
```

## 利用可能なツール

### 記事管理

#### `get_articles`
読書リストから記事を取得します（フィルタリングオプション付き）。

**パラメータ:**
- `project_id` (string, 任意): プロジェクトでフィルタ
- `filter` (string, 任意): Todoistフィルタ構文（例: "due before: today"）
- `limit` (int, 任意): 返す記事の最大数（デフォルト: 100）

#### `get_article_by_id`
特定の記事の詳細情報を取得します。

**パラメータ:**
- `task_id` (string, 必須): TodoistタスクID

#### `add_article`
読書リストに新しい記事を追加します。

**パラメータ:**
- `url` (string, 必須): 記事のURL
- `title` (string, 任意): カスタムタイトル（指定しない場合はURLから抽出）
- `tags` ([]string, 任意): 追加するラベル
- `priority` (int, 任意): 優先度レベル（1-4）
- `due_date` (string, 任意): 自然言語またはYYYY-MM-DD形式の期日

#### `mark_article_read`
記事を既読（完了）にします。

**パラメータ:**
- `task_id` (string, 必須): TodoistタスクID

#### `delete_article`
読書リストから記事を削除します。

**パラメータ:**
- `task_id` (string, 必須): TodoistタスクID

### 整理

#### `search_articles`
キーワードで記事を検索します。

**パラメータ:**
- `query` (string, 必須): 検索キーワード
- `project_id` (string, 任意): 特定のプロジェクトに検索を限定

#### `filter_by_tags`
特定のタグ/ラベルで記事をフィルタします。

**パラメータ:**
- `tags` ([]string, 必須): ラベル名のリスト
- `match_all` (bool, 任意): すべてのタグを必須にする（デフォルト: false）

#### `bulk_update_tags`
複数の記事のタグを一度に更新します。

**パラメータ:**
- `task_ids` ([]string, 必須): タスクIDのリスト
- `add_tags` ([]string, 任意): 追加するタグ
- `remove_tags` ([]string, 任意): 削除するタグ

### 分析

#### `get_article_statistics`
読書統計とインサイトを取得します。

**パラメータ:**
- `project_id` (string, 任意): プロジェクトでフィルタ

返り値: 記事総数、未読数、期限切れ数、今週読んだ数など

#### `archive_old_articles`
指定した日数より古い記事をアーカイブします。

**パラメータ:**
- `days_old` (int, 必須): この日数より古い記事をアーカイブ
- `project_id` (string, 任意): 特定のプロジェクトに限定

### 高度な機能

#### `update_article_priority`
記事の優先度を更新します。

**パラメータ:**
- `task_id` (string, 必須): TodoistタスクID
- `priority` (int, 必須): 新しい優先度（1-4、4が最高）

#### `add_article_note`
記事にメモ/コメントを追加します。

**パラメータ:**
- `task_id` (string, 必須): TodoistタスクID
- `note` (string, 必須): メモの内容

## 開発

### 開発に必要な要件

- Go 1.21以上（Nix を使う場合は `direnv allow` か `nix develop` で用意できます。詳しくは [BUILD.md](BUILD.md)）
- Git

### 開発環境のセットアップ
```bash
# リポジトリをクローン
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# 依存関係をインストール
go mod download

# テストを実行
go test ./...

# サーバーをローカルで実行
export TODOIST_API_TOKEN="your_token"
export TODOIST_PROJECT_ID="your_project_id"
go run ./cmd/server
```

### プロジェクト構造
```
todoist-reader-mcp/
├── cmd/
│   └── server/           # メインアプリケーションのエントリーポイント
│       └── main.go
├── internal/
│   ├── mcp/             # MCPサーバーの実装
│   │   ├── server.go
│   │   └── tools.go
│   ├── todoist/         # Todoist APIクライアント
│   │   ├── client.go
│   │   └── models.go
│   └── handlers/        # ツールハンドラ
│       ├── articles.go
│       ├── analytics.go
│       └── bulk.go
├── go.mod
├── go.sum
├── README.md            # 日本語版README
├── README.en.md         # 英語版README
└── LICENSE
```

### テストの実行
```bash
# すべてのテストを実行
go test ./...

# カバレッジ付きで実行
go test -cover ./...

# レース検出付きで実行
go test -race ./...
```

### ビルド
```bash
# 現在のプラットフォーム向けにビルド
go build -o todoist-reader-mcp ./cmd/server

# 複数のプラットフォーム向けにビルド
GOOS=darwin GOARCH=arm64 go build -o todoist-reader-mcp-darwin-arm64 ./cmd/server
GOOS=linux GOARCH=amd64 go build -o todoist-reader-mcp-linux-amd64 ./cmd/server
GOOS=windows GOARCH=amd64 go build -o todoist-reader-mcp-windows-amd64.exe ./cmd/server
```

## MCP Inspectorでのデバッグ

MCP Inspectorを使ってサーバーをテストできます：
```bash
# Inspectorをインストール
npm install -g @modelcontextprotocol/inspector

# Inspectorを通してサーバーを実行
npx @modelcontextprotocol/inspector todoist-reader-mcp
```

ブラウザで`http://localhost:5173`を開いてサーバーと対話できます。

## トラブルシューティング

### サーバーが接続しない

1. Todoist APIトークンが正しいか確認
2. MCP設定ファイルのバイナリパスを確認
3. Claude Desktopのログを確認: `~/Library/Logs/Claude/`（macOS）

### プロジェクトが見つからない

`TODOIST_PROJECT_ID`が正しいか確認してください。すべてのプロジェクトを対象にする場合は省略できます。

### APIレート制限

TodoistにはAPIレート制限があります。制限に達した場合：
- リクエストの頻度を減らす
- 可能な限りバッチ操作を使う
- 数分待ってから再試行

## コントリビューション

コントリビューションを歓迎します！プルリクエストをお気軽に提出してください。

1. リポジトリをフォーク
2. フィーチャーブランチを作成（`git checkout -b feature/amazing-feature`）
3. 変更をコミット（`git commit -m 'Add some amazing feature'`）
4. ブランチにプッシュ（`git push origin feature/amazing-feature`）
5. プルリクエストを作成

## ロードマップ

- [ ] 複数のTodoistプロジェクトのサポート
- [ ] AI による記事の自動要約
- [ ] 読書時間の推定
- [ ] フルテキスト抽出のためのWebスクレイピング統合
- [ ] Markdown/Obsidianへのエクスポート
- [ ] 定期的な読書目標とリマインダー
- [ ] PDF記事のサポート

## ライセンス

このプロジェクトはMITライセンスの下でライセンスされています。詳細は[LICENSE](LICENSE)ファイルを参照してください。

## 謝辞

- [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk)で構築
- Todoist APIクライアントは[todoist-api-go](https://github.com/CnTeng/todoist-api-go)に触発されました
- 他の「後で読む」サーバー（Pocket MCP、Raindrop.io MCP）からインスピレーションを得ました

## 関連プロジェクト

- [Pocket MCP](https://github.com/kazuph/mcp-pocket) - Pocket用MCPサーバー
- [Raindrop.io MCP](https://github.com/adeze/raindrop-mcp) - Raindrop.io用MCPサーバー
- [Todoist API Go Client](https://github.com/CnTeng/todoist-api-go)

## サポート

問題が発生した場合や質問がある場合：
- [GitHub](https://github.com/foresukecom/todoist-reader-mcp/issues)でIssueを作成
- [MCPドキュメント](https://modelcontextprotocol.io)を確認
- [Todoist APIドキュメント](https://developer.todoist.com)を参照

---
