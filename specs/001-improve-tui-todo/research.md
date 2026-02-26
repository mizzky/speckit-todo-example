# Research: 001-improve-tui-todo

## Decision 1: TUIフレームワークは Bubble Tea + Bubbles + Lip Gloss を採用する

- Decision: Bubble Tea を採用する（推奨度: 高）
- Rationale:
  - `Model/Update/View` の分離が明確で、キーボード操作の状態遷移テストを書きやすい
  - 複数画面（一覧/編集/ヘルプ）を段階的に拡張しやすい
  - 既存 `StoreInterface` を直接利用でき、HTTP層に依存せず統合できる
- Alternatives considered:
  - `tview`（推奨度: 中）: 実装初速は高いが、コールバック中心になり状態管理の追跡が難しくなりやすい
  - `tcell`/`termbox` ベース自作（推奨度: 低）: 自由度は高いが保守コスト・不具合リスクが大きい

## Decision 2: 既存アプリへの統合方式は mode 分岐（tui/server）を採用する

- Decision: `main` に実行モードを追加し、`tui` 既定 + `server` 明示で起動する
- Rationale:
  - 利用者が `go run .` で即座にTUI体験へ入れる
  - `StoreInterface` の1回初期化をそのまま使い回せる
  - 非対話利用は `--mode server` で継続可能
- Alternatives considered:
  - TUI専用バイナリへ分割: 境界は明確だが、小規模リポジトリでは運用・ビルド手順が複雑化
  - HTTP経由でTUIを操作: 既存APIを使えるが、同一プロセス内で不要なI/Oオーバーヘッドと失敗点が増える

## Decision 3: テスト戦略は「状態遷移ユニット + 最小E2E」にする

- Decision: 描画スナップショット中心ではなく、状態遷移とストア呼び出し整合を主対象にする
- Rationale:
  - 端末依存差異に強く、壊れにくいテストになる
  - 既存 `go test` ワークフローに自然に統合できる
  - ユースケース（作成/更新/完了切替/削除）の回帰を小さなテストで担保できる
- Alternatives considered:
  - フル画面スナップショット重視: 見た目回帰には有効だが、端末差異で不安定になりやすい
  - 手動テスト中心: 初期コストは低いが、継続開発で回帰検知が遅れる

## Decision 5: 既定キー操作は矢印キー中心にする

- Decision: デフォルトの移動操作は矢印キー中心とし、補助キーは最小限に限定する
- Rationale:
  - 初回利用者の学習コストを下げられる
  - 操作ガイドを簡潔に保てる
- Alternatives considered:
  - Vim寄りキー（`j/k`）併用: 既存CLIユーザーには便利だが、初回の理解負荷が上がる
  - 完全カスタムキーマップ: 柔軟性は高いがMVP範囲では実装負荷が高い

## Decision 4: 既存データ契約を維持し、UI入力検証を共通化する

- Decision: タイトル必須などの検証ロジックは共通関数に寄せ、HTTP/TUIで同一ルールを適用する
- Rationale:
  - インターフェース間の動作差異を減らせる
  - 仕様の FR-008（既存挙動維持）に適合しやすい
- Alternatives considered:
  - UIごとに個別検証: 実装は早いが、将来的に仕様差異が混入しやすい
