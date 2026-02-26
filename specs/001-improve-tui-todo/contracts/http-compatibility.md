# Contract: Existing Non-Interactive Interface Compatibility

## Purpose

TUI導入後も既存の非対話インターフェースを継続利用可能であることを保証する。

## Compatibility Requirements

- 非対話インターフェースは `--mode server` 指定で継続利用できる
- 既存エンドポイントの振る舞いを変更しない
  - `GET /health`
  - `GET /tasks`
  - `POST /tasks`
  - `GET /tasks/{id}`
  - `PUT /tasks/{id}`
  - `PATCH /tasks/{id}/toggle`
  - `DELETE /tasks/{id}`
- 既存レスポンス形式（Task JSONの主要フィールド）を維持する
- `--data-file` / `TODO_DATA_FILE` の動作を維持する

## Verification Contract

- 既存 `go test`（HTTP/Store系）がTUI導入後も成功する
- `go run . --mode server` 起動時に、TUI関連依存の有無で挙動差異が生じない
