# Feature Specification: TUIライクTODO操作体験の改善

**Feature Branch**: `001-improve-tui-todo`  
**Created**: 2026-02-26  
**Status**: Draft  
**Input**: User description: "現在のワークスペース内のTODO管理アプリをTUIライクに使えるように改善してください。ライブラリ等の技術スタックを追加したい場合は、理由、選択肢を示してください。また、選択肢中での選定推奨度も明示してください。"

## User Scenarios & Testing *(mandatory)*

<!--
  IMPORTANT: User stories should be PRIORITIZED as user journeys ordered by importance.
  Each user story/journey must be INDEPENDENTLY TESTABLE - meaning if you implement just ONE of them,
  you should still have a viable MVP (Minimum Viable Product) that delivers value.
  
  Assign priorities (P1, P2, P3, etc.) to each story, where P1 is the most critical.
  Think of each story as a standalone slice of functionality that can be:
  - Developed independently
  - Tested independently
  - Deployed independently
  - Demonstrated to users independently
-->

### User Story 1 - キーボード中心でタスクを操作する (Priority: P1)

端末利用者として、画面を見ながらキーボード操作だけでタスクの一覧確認・作成・完了切替・削除を行いたい。これにより、低水準コマンドを都度覚えなくても日常的にTODO管理を継続できる。

**Why this priority**: 日常利用の主要価値は「素早いタスク操作」であり、ここが未提供だとTUIライク改善の目的を満たせないため。

**Independent Test**: 端末から対話画面を起動し、マウスを使わずに1件作成・1件完了切替・1件削除まで完了できれば独立して価値を検証できる。

**Acceptance Scenarios**:

1. **Given** タスクが0件以上ある状態, **When** 利用者が対話画面を起動する, **Then** 現在のタスク一覧と主な操作キーが1画面で確認できる
2. **Given** 一覧画面を表示中, **When** 利用者が新規タスク作成操作を実行して必須項目を入力する, **Then** タスクが追加され一覧に即時反映される
3. **Given** 一覧で既存タスクが選択されている, **When** 利用者が完了切替または削除操作を行う, **Then** 対象タスクの状態変更結果が画面上に反映される

---

### User Story 2 - 文脈を失わずに詳細を編集する (Priority: P2)

端末利用者として、一覧の文脈を保ったまま選択中タスクの詳細表示・編集を行いたい。これにより、複数タスクを連続で見直す作業負荷を下げられる。

**Why this priority**: 一覧操作に続く主要フローであり、編集効率が低いとTUI体験の実用性が大きく低下するため。

**Independent Test**: 一覧から1件を選択し、タイトルまたは説明の更新を行って一覧に戻り、変更内容が反映されることを確認できれば独立検証できる。

**Acceptance Scenarios**:

1. **Given** 一覧画面で任意タスクが選択されている, **When** 利用者が詳細表示または編集操作を行う, **Then** 対象タスクの内容を参照・更新できる
2. **Given** 編集可能画面を表示中, **When** 利用者が保存を実行する, **Then** 検証エラーがなければ更新が保存され一覧へ反映される

---

### User Story 3 - 迷わない操作支援を得る (Priority: P3)

初めて利用する人として、利用可能なキー操作やエラー時の対処方法を画面内で理解したい。これにより、ドキュメントを別途開かずに操作を継続できる。

**Why this priority**: コア操作の次に重要な体験であり、学習コスト削減と継続利用に直結するため。

**Independent Test**: 初回利用者がヘルプ表示を開き、1件の作成と1件の完了切替を外部ドキュメントなしで実行できれば独立検証できる。

**Acceptance Scenarios**:

1. **Given** 対話画面を表示中, **When** 利用者がヘルプ表示操作を行う, **Then** 主要キー操作と期待動作が確認できる
2. **Given** 無効入力や不正操作が発生した, **When** システムが検証する, **Then** 利用者が次に取るべき行動を理解できるメッセージが表示される

---

### Edge Cases

<!--
  ACTION REQUIRED: The content in this section represents placeholders.
  Fill them out with the right edge cases.
-->

- タスク件数が多い場合でも、表示領域外のタスクへ移動し操作できること
- 入力中にキャンセルした場合、未保存変更が誤って確定されないこと
- 必須項目（タイトル）が空の場合、保存せずに理由を表示すること
- 選択中タスクが別操作で削除済みだった場合、一覧の再読込と再選択ができること
- データ永続化先が一時的に書き込み失敗した場合、利用者に失敗を通知し再試行手段を示すこと

## Requirements *(mandatory)*

<!--
  ACTION REQUIRED: The content in this section represents placeholders.
  Fill them out with the right functional requirements.
-->

### Functional Requirements

- **FR-001**: システムは端末上での対話型UIを提供し、利用者がキーボード操作のみで主要機能へアクセスできなければならない
- **FR-002**: システムは一覧表示で各タスクの識別情報（少なくともタイトルと完了状態）を確認可能にしなければならない
- **FR-003**: 利用者は対話画面からタスクの作成・更新・完了切替・削除を実行できなければならない
- **FR-004**: システムは各操作の成功・失敗結果を画面上で即時にフィードバックしなければならない
- **FR-005**: システムは必須入力の検証を行い、不正入力時に修正可能な案内を表示しなければならない
- **FR-010**: システムはタスクのタイトルおよび説明において語間空白（例: "買い物 メモ"）を許可しなければならない。ただしタイトルが空白のみの場合は無効として扱わなければならない
- **FR-006**: システムは操作ヘルプを画面内から参照可能にし、主要キー操作の意味を提示しなければならない
- **FR-007**: システムは入力キャンセル時に未保存変更を確定せず、利用者を元の文脈へ戻さなければならない
- **FR-008**: システムは既存のデータ保持挙動（メモリ保持または設定済み永続化）を維持し、UI追加によって既存データ操作仕様を破壊してはならない
- **FR-009**: 追加のライブラリまたは技術スタックを採用する必要がある場合、実装着手前に「採用理由」「比較可能な選択肢」「各選択肢の推奨度（高・中・低）」を提示し、合意可能な形で記録しなければならない

### Assumptions & Dependencies

- 利用者はローカル端末でアプリを起動し、対話的に操作する
- 既存のタスクデータ構造（タイトル、説明、期限、完了状態、作成日時、ID）は継続利用する
- 権限管理やマルチユーザー機能は本機能の対象外とする
- ネットワーク越しの遠隔操作最適化は本機能の対象外とする
- 既存の非対話的な外部操作インターフェースは互換性を維持する

### Key Entities *(include if feature involves data)*

- **Task**: 管理対象のTODO項目。主要属性はID、タイトル、説明、期限、完了状態、作成日時
- **Task Collection View**: タスク一覧の表示コンテキスト。選択中タスク、表示範囲、並び順、絞り込み状態を持つ
- **Interaction Session**: 1回の対話操作の状態。現在画面、入力中フィールド、直近の操作結果メッセージを持つ

## Success Criteria *(mandatory)*

<!--
  ACTION REQUIRED: Define measurable success criteria.
  These must be technology-agnostic and measurable.
-->

### Measurable Outcomes

- **SC-001**: 初回利用者の80%以上が、外部ドキュメントを見ずに5分以内で「作成→完了切替→削除」の一連操作を完了できる
- **SC-002**: 日常利用者が10件のタスク状態更新を3分以内で完了できる
- **SC-003**: 主要操作（作成・更新・完了切替・削除）において、操作結果の誤認（意図と異なる状態遷移）が5%未満である
- **SC-004**: 操作方法に関する初期問い合わせ・手戻り報告が、現行のコマンド直接操作運用時と比較して30%以上減少する
