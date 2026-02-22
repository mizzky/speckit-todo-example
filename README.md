# TODO アプリ (Go, メモリ保持)

最小構成の TODO サーバ（メモリ保持、Go標準ライブラリのみ）。

実行:

```bash
go run .
```

主要エンドポイント:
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

