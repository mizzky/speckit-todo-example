package main

import "errors"

// StoreInterface はストレージ実装が満たす必要のある操作を定義します。
// 既存の in-memory `Store` はこの契約を満たします。
type StoreInterface interface {
	// Create 新しいタスクを保存して、新しいタスクを返す。
	Create(t *Task) *Task

	// List 既存タスクのスライスを返す（スライス内の各要素は呼び出し側で安全に読めるコピーであることが期待される）。
	List() []*Task

	// Get 指定IDのタスクを返す。存在しない場合は (nil, false)。
	Get(id int64) (*Task, bool)

	// Update 指定IDのタスクを更新して更新後のタスクを返す。
	// 存在しない場合はエラーを返す。
	Update(id int64, upd *Task) (*Task, error)

	// Delete 指定IDのタスクを削除する。削除成功時は true。
	Delete(id int64) bool

	// Toggle 完了状態を反転して更新後のタスクを返す。存在しない場合はエラー。
	Toggle(id int64) (*Task, error)
}

// ErrNotFound はストア実装で共通して使える簡易エラーです。
var ErrNotFound = errors.New("not found")
