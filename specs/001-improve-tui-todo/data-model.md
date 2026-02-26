# Data Model: 001-improve-tui-todo

## Entity: Task

- Purpose: TODO 管理対象のドメインデータ
- Fields:
  - `id` (int64, required, immutable): 一意識別子
  - `title` (string, required): 表示名
  - `description` (string, optional): 詳細説明
  - `due_date` (string, optional): 期限情報（現行互換の文字列形式）
  - `completed` (bool, required): 完了状態
  - `created_at` (time, required, immutable): 作成日時
- Validation Rules:
  - `title` は空白のみ不可
  - `id` と `created_at` は作成時にのみ設定
- State Transitions:
  - `completed`: `false -> true` / `true -> false`（toggle）
  - `title/description/due_date`: 更新操作で変更可

## Entity: TaskCollectionView

- Purpose: TUI 一覧画面の表示・選択状態
- Fields:
  - `items` ([]Task): 現在表示中のタスク群
  - `selected_index` (int, required): 現在選択行
  - `scroll_offset` (int, required): 先頭表示位置
  - `filter_completed` (enum: all|completed|active, optional): 表示フィルタ
- Validation Rules:
  - `selected_index` は `items` 範囲内であること
  - `scroll_offset` は 0 以上であること
- State Transitions:
  - キー操作で `selected_index` と `scroll_offset` が同期更新される
  - データ更新後は範囲外インデックスを最寄り有効値へ補正する

## Entity: InteractionSession

- Purpose: 1セッション中の画面遷移と入力状態の管理
- Fields:
  - `mode` (enum: list|create|edit|help|confirm_delete): 現在画面
  - `input_buffer` (map[string]string): 入力中フィールド値
  - `flash_message` (string, optional): 直近の成功/失敗メッセージ
  - `dirty` (bool): 未保存変更の有無
- Validation Rules:
  - `mode=edit/create` かつ `dirty=true` の状態でキャンセル時は確認または破棄を明示
  - エラー時は `flash_message` が空にならないこと
- State Transitions:
  - `list -> create/edit/help/confirm_delete`
  - `create/edit -> list`（保存成功またはキャンセル）
  - `confirm_delete -> list`（確定または取消）

## Relationships

- `TaskCollectionView.items` は `Task` の投影
- `InteractionSession` は `TaskCollectionView` と連動し、操作結果を `flash_message` 経由で利用者へ提示
