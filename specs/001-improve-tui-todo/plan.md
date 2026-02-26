# Implementation Plan: TUIライクTODO操作体験の改善

**Branch**: `001-improve-tui-todo` | **Date**: 2026-02-26 | **Spec**: `/specs/001-improve-tui-todo/spec.md`
**Input**: Feature specification from `/specs/001-improve-tui-todo/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

既存のTODOアプリに、キーボード中心で操作可能な対話型UIを追加する。既定起動モードは `tui` としつつ、`server` モードを明示指定することで既存の非対話インターフェースも継続利用可能にする。技術選定は Phase 0 で比較し、採用理由・代替案・推奨度を明示して合意形成可能な設計にする。

## Technical Context

<!--
  ACTION REQUIRED: Replace the content in this section with the technical details
  for the project. The structure here is presented in advisory capacity to guide
  the iteration process.
-->

**Language/Version**: Go 1.20  
**Primary Dependencies**: Go標準ライブラリ、`github.com/charmbracelet/bubbletea`、`github.com/charmbracelet/bubbles`、`github.com/charmbracelet/lipgloss`  
**Storage**: メモリストア、JSONファイル永続化（既存 `--data-file` / `TODO_DATA_FILE`）  
**Testing**: `go test`（既存ユニット/統合寄りテスト） + TUIのモデル遷移テスト追加  
**Target Platform**: Linux端末（TTY）
**Project Type**: 単一Goプロジェクト（HTTPサーバ + TUI CLI）  
**Performance Goals**: キー入力から画面反映まで体感遅延100ms未満（通常操作時）  
**Constraints**: 既存の非対話インターフェース提供維持（`server` モードで利用可能）、既存ストア契約維持、単一プロセス前提  
**Scale/Scope**: 単一ユーザーのローカルTODO管理、タスク数は数十〜数百件規模

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- `.specify/memory/constitution.md` はプレースホルダであり、拘束力のある原則/ゲートが未定義
- 暫定ゲート（本計画で適用）
  - Spec整合: `spec.md` の FR/SC/シナリオを満たすこと
  - 後方互換: 既存の非対話インターフェースを継続提供し、ストア契約を維持すること
  - 選定透明性: 技術追加時に理由・選択肢・推奨度を記録すること
- 判定: PASS（明示的違反なし）

### Post-Design Constitution Check

- Phase 0 の選定結果を反映し、技術選定の理由・代替案・推奨度を `research.md` に記録済み
- 設計成果物（データモデル/契約/導入手順）は後方互換要件と整合
- 判定: PASS（追加の例外申請不要）

## Project Structure

### Documentation (this feature)

```text
specs/001-improve-tui-todo/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
.
├── main.go
├── handlers.go
├── store_interface.go
├── store.go
├── store_file.go
├── handlers_test.go
├── store_file_test.go
├── docs/
│   └── specs/
└── specs/
    └── 001-improve-tui-todo/
```

**Structure Decision**: 単一Goプロジェクト構成を維持し、TUI用コードとテストをリポジトリ直下（既存ファイル群と同階層）に追加する。既存HTTP/Store実装を再利用して重複ロジックを避ける。

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None | N/A | N/A |
