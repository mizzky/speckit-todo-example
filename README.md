# TODO アプリ (Go, TUI + サーバ)

キーボード中心で操作できるTUIと、非対話のHTTPサーバモードを備えたTODOアプリ。

実行（既定: TUI）:

```bash
go run .
```

サーバモードで実行:

```bash
go run . --mode server
```

単一バイナリ（Go実行環境なしで実行）
-------------------

Linux/Windows向けバイナリを作成:

```bash
./scripts/build-cross.sh
```

生成物:

- `dist/todo-linux-amd64`
- `dist/todo-windows-amd64.exe`

実行例（Linux）:

```bash
./dist/todo-linux-amd64
./dist/todo-linux-amd64 --mode server
./dist/todo-linux-amd64 --data-file ./data/todo.json
```

実行例（Windows）:

```powershell
.\dist\todo-windows-amd64.exe
.\dist\todo-windows-amd64.exe --mode server
.\dist\todo-windows-amd64.exe --data-file .\data\todo.json
```

主要エンドポイント（`--mode server` 時）:
- `GET /health` — サーバ稼働確認
- `GET /tasks` — タスク一覧取得
- `POST /tasks` — タスク作成
- `GET /tasks/{id}` — タスク取得
- `PUT /tasks/{id}` — タスク更新
- `PATCH /tasks/{id}/toggle` — 完了/未完了切替
- `DELETE /tasks/{id}` — タスク削除

API使用例

- タスク作成 (POST /tasks)

```bash
curl -sS -X POST http://localhost:8080/tasks \
	-H "Content-Type: application/json" \
	-d '{"title":"買い物","description":"牛乳"}'
```

期待されるレスポンス (201 Created):

```json
{
	"id": 1,
	"title": "買い物",
	"description": "牛乳",
	"due_date": "",
	"completed": false,
	"created_at": "2026-02-22T12:34:56Z"
}
```

- タスク一覧取得 (GET /tasks)

```bash
curl http://localhost:8080/tasks
```

期待されるレスポンス (200 OK):

```json
[
	{ "id": 1, "title": "買い物", "description": "牛乳", "due_date": "", "completed": false, "created_at": "..." }
]
```

- タスク更新 (PUT /tasks/{id})

```bash
curl -sS -X PUT http://localhost:8080/tasks/1 \
	-H "Content-Type: application/json" \
	-d '{"title":"買い物2","description":"卵"}'
```

- 完了切替 (PATCH /tasks/{id}/toggle)

```bash
curl -sS -X PATCH http://localhost:8080/tasks/1/toggle
```

- タスク削除 (DELETE /tasks/{id})

```bash
curl -sS -X DELETE http://localhost:8080/tasks/1
```

備考
- 本サーバはメモリ保持のため再起動でデータは消えます。
- 実運用では永続化や認証を追加してください。

永続化 (data-file)
-------------------

このアプリは JSON ファイルを用いた永続化をサポートします。起動時に `--data-file` フラグでファイルパスを指定するか、環境変数 `TODO_DATA_FILE` を設定してください。指定がない場合はメモリ内ストアを使用し、再起動でデータは失われます。

例:

```bash
# フラグで指定
go run . --mode tui --data-file ./data/todo.json

# 環境変数で指定
export TODO_DATA_FILE=./data/todo.json
go run .
```

動作と注意点:

- ファイルのフォーマットは内部的に次のような JSON です（`next_id` と `tasks` 配列）:

```json
{
	"next_id": 3,
	"tasks": [ ... ]
}
```

- 書き込みは原子的に行われます: 一時ファイルへ書き込んでから `rename` によって切り替えます。通常の運用ではファイルが途中で壊れるリスクは低減されますが、OS やファイルシステムの特性に依存します。
- 起動時にファイルが存在しない場合は空のストアが作成されます。既存ファイルが破損していると起動時にエラーとなる場合があります。
- 現在の実装は単一プロセスでの使用を想定しています。複数プロセスで同一ファイルを同時に扱うと競合が発生するため、必要ならファイルロックや外部DBを検討してください。
- デフォルトで各変更時に同期的にファイルへ書き込みます。高頻度の更新がある場合はパフォーマンスや耐久性のトレードオフを検討してください（バッチ書き込みや WAL 方式など）。

バックアップと移行
-------------------

- 運用でスキーマ変更やアップグレードを行う場合、既存ファイルを `.bak` などで事前にバックアップしてください。
- 簡易な移行は新スキーマに合わせた読み取り/変換ロジックを実装し、起動時に変換してから書き戻す方法が考えられます。


