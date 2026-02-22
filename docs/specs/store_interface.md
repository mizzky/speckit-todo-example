# Store インターフェース設計と永続化 JSON スキーマ

## 目的
- in-memory `Store` と file-backed `FileStore` を容易に差し替え可能にするためのインターフェース設計。

## `StoreInterface`（要約）
- `Create(t *Task) *Task`
- `List() []*Task`
- `Get(id int64) (*Task, bool)`
- `Update(id int64, upd *Task) (*Task, error)`
- `Delete(id int64) bool`
- `Toggle(id int64) (*Task, error)`

実装は `store_interface.go` に定義済。

## JSON ファイルスキーマ（提案）
- ルートオブジェクト

```json
{
  "next_id": 123,
  "tasks": [
    {
      "id": 1,
      "title": "買い物",
      "description": "牛乳",
      "due_date": "2026-03-01T15:00:00Z",
      "completed": false,
      "created_at": "2026-02-22T12:34:56Z"
    }
  ]
}
```

### 設計上の注意
- 書き込みは原子的に行う（tmpファイルへ書き込み後 rename）。
- 起動時はファイルを読み込み、破損やパースエラー時はログ出力の上で空データで起動するか起動失敗とするか選べる（実装オプション）。
- 同時プロセスで同一ファイルを共有するユースケースは想定しない（必要ならファイルロックを追加）。
- `due_date`/`created_at` は ISO8601 文字列で保持。

## マイグレーション / バックアップ
- スキーマ変更時は既存ファイルを `.bak` にコピーしてから変換処理を行う。小規模実装では手動運用で十分。
