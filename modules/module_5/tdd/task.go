package tdd

import (
	"errors"
	"strings"
)

// ErrNilTask is returned when an operation requires a task
// but receives a nil task pointer.
var ErrNilTask = errors.New("task cannot be nil")

// ErrEmptyTitle is returned when an operation requires a
// task title but the title is empty or contains only whitespace.
var ErrEmptyTitle = errors.New("task title cannot be empty")

// Task represents an individual task.
type Task struct {
    Title     string
    Completed bool
}

// NewTask creates and returns a new Task.
//
// Requirements:
// - Accept a task title as a string.
// - Remove leading and trailing whitespace from the title.
// - Set Completed to false for every newly created task.
// - Return the newly created Task.
// - Do not add fields or other functionality.
func NewTask(title string) Task {
    return Task{
		Title: strings.TrimSpace(title),
		Completed: false,
	}
}

// Complete marks a task as completed.
//
// Requirements:
// - Use a pointer receiver so the Task can be modified.
// - Return ErrNilTask if the receiver is nil.
// - Return ErrEmptyTitle if the task title is empty or contains
//   only whitespace.
// - If validation succeeds, set Completed to true.
// - Return nil when the operation succeeds.
// - Do not modify the task when validation fails.
func (task *Task) Complete() error {
	if task == nil {
		return ErrNilTask
	}
	if len(strings.TrimSpace(task.Title)) == 0{
		return ErrEmptyTitle
	}
    task.Completed = true
    return nil
}

// IsComplete reports whether a task has been completed.
//
// Requirements:
// - Return the value of the Task's Completed field.
// - Do not modify the Task.
// - Use a value receiver.
func (task Task) IsComplete() bool {
    return task.Completed
}