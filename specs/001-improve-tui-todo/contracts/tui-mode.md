# Contract: TUI Mode Interface

## Purpose

端末上の対話型操作（TUI）で、既存TODO機能をキーボード中心に提供する。

## Launch Contract

- Command:
  - `go run .`（既定）
  - `go run . --mode tui`
- Optional persistence:
  - `go run . --mode tui --data-file ./data/todo.json`
  - `TODO_DATA_FILE=./data/todo.json go run . --mode tui`
- Exit behavior:
  - 正常終了時は `0`
  - 起動不能（ストア初期化失敗等）は非 `0`

## Interaction Contract

- Initial Screen:
  - タスク一覧、選択行、主要キーガイド、操作結果メッセージ領域を表示
- Required Actions:
  - 新規作成
  - 編集
  - 完了切替
  - 削除（確認付き）
  - ヘルプ表示
  - 終了

## Keybinding Contract (default)

- `↑`: 選択を上へ
- `↓`: 選択を下へ
- `n`: 新規作成
- `e`: 編集
- `space`: 完了切替
- `d`: 削除確認
- `?`: ヘルプ表示切替
- `enter`: 現在文脈での確定
- `esc`: キャンセル / 一覧へ戻る
- `q`: 終了

## Validation & Error Contract

- `title` が空の場合は保存せず、修正可能なエラーメッセージを表示
- `title` と `description` は語間空白を含んでも保存できる
- `title` が空白文字のみの場合は保存せず、修正可能なエラーメッセージを表示
- 削除・更新対象が存在しない場合は一覧を再読込し、失敗理由を表示
- 永続化失敗時は失敗を表示し、利用者が再試行可能な状態を維持

## Compatibility Contract

- 既存ストア契約（`StoreInterface`）の意味を変更しない
- TUI追加により既存の非対話インターフェースを破壊しない
