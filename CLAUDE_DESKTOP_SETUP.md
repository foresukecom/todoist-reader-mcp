# Claude Desktop セットアップガイド

このガイドでは、macOS上のClaude Desktopで Todoist Reader MCPサーバーを使用する方法を説明します。

## 前提条件

- macOS（Apple Silicon）
- Claude Desktop がインストール済み
- Todoist アカウントとAPIトークン

## セットアップ手順

### 1. 設定ファイルの作成

プロジェクトディレクトリで設定ファイルを作成します:

```bash
cd /path/to/todoist-reader-mcp
cp config.example.toml config.toml
```

### 2. config.toml の編集

`config.toml` を編集して、Todoist の情報を入力します:

```toml
[todoist]
api_token = "あなたのTodoistAPIトークン"
project_id = "あなたのプロジェクトID"
```

#### Todoist APIトークンの取得方法:

1. [Todoist 設定 → 連携機能](https://todoist.com/prefs/integrations)にアクセス
2. 「開発者」セクションまでスクロール
3. APIトークンをコピー

#### プロジェクトIDの取得方法:

1. WebブラウザでTodoistを開く
2. 読書リスト用のプロジェクトに移動
3. URLを確認: `https://todoist.com/app/project/1234567890`
4. 末尾の数字がプロジェクトID


### 3. Claude Desktop の設定

Claude Desktop の設定ファイルを編集します:

```bash
open ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

以下の内容を追加（または既存の設定にマージ）してください:

```json
{
  "mcpServers": {
    "todoist-reader": {
      "command": "/path/to/todoist-reader-mcp/todoist-reader-mcp-darwin-arm64",
      "env": {
        "TODOIST_MCP_CONFIG": "/path/to/todoist-reader-mcp/config.toml"
      }
    }
  }
}
```

**重要**:
- `command` のパスは macOS 用バイナリ (`todoist-reader-mcp-darwin-arm64`) を指定
- `TODOIST_MCP_CONFIG` で設定ファイルのフルパスを指定

### 4. Claude Desktop の再起動

Claude Desktop を完全に終了して再起動します:

1. Claude Desktop を終了
2. 念のため、Activity Monitor で Claude のプロセスが完全に終了していることを確認
3. Claude Desktop を起動

### 5. 動作確認

Claude Desktop で以下のように話しかけてみてください:

```
未読の記事を表示して
```

または:

```
Todoistの読書リストを見せて
```

## トラブルシューティング

### サーバーが起動しない場合

1. **Claude Desktop のログを確認**:
   ```bash
   tail -f ~/Library/Logs/Claude/mcp*.log
   ```

2. **バイナリの実行権限を確認**:
   ```bash
   chmod +x /path/to/todoist-reader-mcp/todoist-reader-mcp-darwin-arm64
   ```

3. **設定ファイルの内容を確認**:
   ```bash
   cat /path/to/todoist-reader-mcp/config.toml
   ```

4. **手動でサーバーを実行してエラーを確認**:
   ```bash
   cd /path/to/todoist-reader-mcp
   TODOIST_MCP_CONFIG=./config.toml ./todoist-reader-mcp-darwin-arm64
   ```
   Ctrl+C で終了

### "記事が見つかりません" と表示される場合

1. プロジェクトIDが正しいか確認
2. 実際にTodoistのそのプロジェクトにタスクが存在するか確認
3. Todoist Web UIで確認してみてください

### APIエラーが発生する場合

1. APIトークンが正しいか確認
2. Todoistの設定画面で新しいトークンを生成してみてください
3. ネットワーク接続を確認

## 利用可能なコマンド例

Claude Desktop で以下のような自然な日本語で話しかけることができます:

### 記事一覧の取得
- 「未読の記事を表示して」
- 「優先度の高い記事を5件表示して」
- 「今週期限の記事を教えて」

### 記事の詳細表示
- 「タスクID 12345678 の詳細を表示して」

### 記事内容の取得と要約 ✨ **新機能**
- 「最初の記事の内容を取得して」
- 「タスクID 12345678 の記事を読んで」
- 「この記事を3つのポイントで要約して、タスクにメモして」

**利点**: Claude Desktopとの会話の中で要約するため、追加のAPI課金は発生しません！

## 次のステップ

現在実装されている機能:
- ✅ 記事の閲覧
- ✅ 記事の詳細表示
- ✅ 記事内容の取得（Claude Desktop内で要約可能）
- ✅ タスクへのメモ追加

今後追加予定の機能:
- 記事の追加
- 既読マークの設定
- 記事の削除
- キーワード検索
- タグ管理
- 統計情報

---

ご不明な点があれば、GitHubのIssueでお知らせください。
