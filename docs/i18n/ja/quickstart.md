# 9RouterX クイックスタート（日本語）

このガイドは [日本語 README](./README.md) を補足するものです。完全なドキュメントは英語 README と [wiki](https://yanstd888.github.io/9routerx/) を参照してください。

## 必要条件

- **バイナリ実行:** Node.js は不要（単一の Go バイナリ）。
- **ソースからビルド:** Go 1.27 と Bun 1.x（ダッシュボードはバイナリに埋め込まれるため、先に web をビルド）、その後 `make build`。
- **Node.js >= 18:** npm ラッパーのインストール時のみ必要。

## ポートとデータベース

- 既定ポート: `20128`。
- SQLite データベース: `DATA_DIR/db/data.sqlite`。
- 9Router / 9router-go とはドロップイン互換: `providers`、OAuth 接続、コンボ、クライアント API キー、使用履歴は移行なしで引き継がれます。

| モード | 既定の `DATA_DIR` |
| :--- | :--- |
| Linux / macOS | `~/.9router` |
| Windows | `%APPDATA%\9router` |
| Docker | `~/.9router:/data` をマウントし `-e DATA_DIR=/data` |

> **警告:** 同じ SQLite ファイルで 9Router と 9RouterX を同時に実行しないでください。先に古いプロセスを停止し、書き込みロックを保持するバイナリが 1 つだけになるようにします。

## 最初のステップ

1. インストール: `npm install -g 9routerx`（または Releases からバイナリをダウンロード）。
2. 起動: `9routerx`。
3. `http://localhost:20128` を開き、`123456` でログインしてパスワードを変更。
4. API キーを作成: **Settings → API Keys → Create Key**。
5. **Providers** でプロバイダー接続を追加。
6. （任意）多段フェイルオーバー用の **Combo** を作成。

## すぐに試せる無料モデル

有料キーなしでも、`oc/big-pickle`（OpenCode Free）などの無料モデルで試せます。一部のモデルは初回のみ OAuth ログインが必要です（例: Google 経由の `antigravity/gemini-3.7-flash-medium`）。

## トラブルシューティング

- **401 Authentication required:** ゲートウェイ API キーがまだありません — **Settings → API Keys** で作成してください。
- **ゲートウェイが応答しない:** ポート `20128` が別のプロセスに使われていないか確認してください。
- **クォータ切れ:** 9RouterX はコンボ使用時に安価/無料モデルへ自動フォールバックします。
