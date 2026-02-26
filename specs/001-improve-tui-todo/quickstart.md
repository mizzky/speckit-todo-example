# Quickstart: 001-improve-tui-todo

## 1. 既定モード（TUI）確認

```bash
go run .
```

- 期待結果: TUIが起動し、一覧画面とキーガイドが表示される

## 2. 明示的にTUIモード起動

```bash
go run . --mode tui
```

- 期待結果: タスク一覧とキーガイドが表示され、キーボード操作が可能

## 3. 非対話互換モード（サーバ）確認

```bash
go run . --mode server
```

- 期待結果: 従来どおり `:8080` でサーバ起動

## 4. 永続化付きTUI起動

```bash
go run . --mode tui --data-file ./data/todo.json
```

または

```bash
TODO_DATA_FILE=./data/todo.json go run . --mode tui
```

## 5. 最小操作確認

1. `n` で新規作成を開く
2. タイトル入力後 `enter` で保存
3. 一覧で対象を選び `space` で完了切替
4. `d` で削除確認、`enter` で確定
5. `q` で終了

## 6. 回帰確認

```bash
go test ./...
```

- 期待結果: 既存のHTTP/ストアテストが継続して成功
