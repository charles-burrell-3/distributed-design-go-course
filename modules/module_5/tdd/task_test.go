package tdd

import "testing"

func TestNewTask(t *testing.T) {
	tests := []struct {
		name          string
		title         string
		expectedTitle string
	}{
		{
			name:          "creates task",
			title:         "Write documentation",
			expectedTitle: "Write documentation",
		},
		{
			name:          "trims leading whitespace",
			title:         "  Write documentation",
			expectedTitle: "Write documentation",
		},
		{
			name:          "trims trailing whitespace",
			title:         "Write documentation  ",
			expectedTitle: "Write documentation",
		},
		{
			name:          "trims surrounding whitespace",
			title:         "  Write documentation  ",
			expectedTitle: "Write documentation",
		},
		{
			name:          "accepts empty title",
			title:         "",
			expectedTitle: "",
		},
		{
			name:          "accepts whitespace-only title",
			title:         "   ",
			expectedTitle: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			task := NewTask(test.title)

			if task.Title != test.expectedTitle {
				t.Errorf(
					"expected title %q, got %q",
					test.expectedTitle,
					task.Title,
				)
			}

			if task.Completed {
				t.Error("new task should not be completed")
			}
		})
	}
}

func TestComplete(t *testing.T) {
	tests := []struct {
		name          string
		task          *Task
		expectedError error
		expectedState bool
	}{
		{
			name: "completes valid task",
			task: &Task{
				Title:     "Write documentation",
				Completed: false,
			},
			expectedError: nil,
			expectedState: true,
		},
		{
			name: "completing an already completed task succeeds",
			task: &Task{
				Title:     "Write documentation",
				Completed: true,
			},
			expectedError: nil,
			expectedState: true,
		},
		{
			name:          "nil task returns ErrNilTask",
			task:          nil,
			expectedError: ErrNilTask,
		},
		{
			name: "empty title returns ErrEmptyTitle",
			task: &Task{
				Title:     "",
				Completed: false,
			},
			expectedError: ErrEmptyTitle,
			expectedState: false,
		},
		{
			name: "whitespace-only title returns ErrEmptyTitle",
			task: &Task{
				Title:     "   ",
				Completed: false,
			},
			expectedError: ErrEmptyTitle,
			expectedState: false,
		},
		{
			name: "failed completion does not change existing state",
			task: &Task{
				Title:     "",
				Completed: true,
			},
			expectedError: ErrEmptyTitle,
			expectedState: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.task == nil {
				err := test.task.Complete()

				if err != test.expectedError {
					t.Errorf(
						"expected error %v, got %v",
						test.expectedError,
						err,
					)
				}

				return
			}

			err := test.task.Complete()

			if err != test.expectedError {
				t.Errorf(
					"expected error %v, got %v",
					test.expectedError,
					err,
				)
			}

			if test.task.Completed != test.expectedState {
				t.Errorf(
					"expected Completed to be %t, got %t",
					test.expectedState,
					test.task.Completed,
				)
			}
		})
	}
}

func TestIsComplete(t *testing.T) {
	tests := []struct {
		name          string
		task          Task
		expectedValue bool
	}{
		{
			name: "incomplete task returns false",
			task: Task{
				Title:     "Write documentation",
				Completed: false,
			},
			expectedValue: false,
		},
		{
			name: "completed task returns true",
			task: Task{
				Title:     "Write documentation",
				Completed: true,
			},
			expectedValue: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			originalState := test.task.Completed

			result := test.task.IsComplete()

			if result != test.expectedValue {
				t.Errorf(
					"expected IsComplete to return %t, got %t",
					test.expectedValue,
					result,
				)
			}

			if test.task.Completed != originalState {
				t.Error("IsComplete should not modify the task")
			}
		})
	}
}
