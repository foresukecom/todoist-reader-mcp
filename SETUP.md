# セットアップガイド

このガイドでは、Todoist Reader MCPサーバーのセットアップ方法を説明します。

## 1. 設定ファイルの作成

まず、設定ファイルを作成します:

```bash
cp config.example.toml config.toml
```

## 2. Todoist APIトークンの取得

1. [Todoist 設定 → 連携機能](https://todoist.com/prefs/integrations)にアクセス
2. 「開発者」セクションまでスクロール
3. APIトークンをコピー

## 3. プロジェクトIDの取得

1. WebブラウザでTodoistを開く
2. 読書リスト用のプロジェクトに移動
3. URLを確認: `https://todoist.com/app/project/1234567890`
4. 末尾の数字（例: `1234567890`）がプロジェクトID

## 4. 設定ファイルの編集

`config.toml`を編集して、取得した情報を入力します:

```toml
[todoist]
api_token = "あなたのAPIトークン"
project_id = "あなたのプロジェクトID"
```

## 5. ビルド

サーバーをビルドします:

```bash
go build -o todoist-reader-mcp ./cmd/server
```

## 6. Claude Desktopでの設定

Claude Desktopの設定ファイルを編集します:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "todoist-reader": {
      "command": "/path/to/todoist-reader-mcp",
      "env": {
        "TODOIST_MCP_CONFIG": "/path/to/config.toml"
      }
    }
  }
}
```

**注意**: `/path/to/todoist-reader-mcp` と `/path/to/config.toml` を実際のパスに置き換えてください。

## 7. テスト

Claude Desktopを再起動して、以下のように話しかけてみてください:

```
未読の記事を表示して
```

## トラブルシューティング

### 設定ファイルが見つからない

`TODOIST_MCP_CONFIG` 環境変数で設定ファイルのパスを指定できます。
指定しない場合は、カレントディレクトリの `config.toml` が使用されます。

### APIトークンが無効

Todoistの設定画面で新しいAPIトークンを生成してください。

### プロジェクトが見つからない

プロジェクトIDが正しいか確認してください。
または、Todoist Web UIで実際にプロジェクトが存在するか確認してください。
