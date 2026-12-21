package inputoutput

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReadLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "multiple lines",
			input: "First\nSecond\nThird\n",
			want:  []string{"First", "Second", "Third"},
		},
		{
			name:  "single line",
			input: "Hello, Go!",
			want:  []string{"Hello, Go!"},
		},
		{
			name:  "empty input",
			input: "",
			want:  []string{},
		},
		{
			name:  "blank lines",
			input: "First\n\nThird\n",
			want:  []string{"First", "", "Third"},
		},
		{
			name:  "multiple blank lines",
			input: "\n\n",
			want:  []string{"", ""},
		},
		{
			name:  "line containing spaces",
			input: "  Hello  \nWorld",
			want:  []string{"  Hello  ", "World"},
		},
		{
			name:  "carriage return line endings",
			input: "First\r\nSecond\r\n",
			want:  []string{"First", "Second"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)

			got, err := ReadLines(reader)
			if err != nil {
				t.Fatalf("ReadLines returned unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadLines() = %#v; want %#v", got, tt.want)
			}
		})
	}
}

func TestReadLinesNilReader(t *testing.T) {
	got, err := ReadLines(nil)

	if err == nil {
		t.Fatal("expected an error for nil reader")
	}

	if got != nil {
		t.Errorf("expected nil result for nil reader; got %#v", got)
	}
}

type failingReader struct{}

func (f failingReader) Read([]byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

func TestReadLinesReaderError(t *testing.T) {
	_, err := ReadLines(failingReader{})

	if err == nil {
		t.Fatal("expected an error from failing reader")
	}
}

func TestWriteLines(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{
			name:  "multiple lines",
			lines: []string{"First", "Second", "Third"},
			want:  "First\nSecond\nThird\n",
		},
		{
			name:  "single line",
			lines: []string{"Hello, Go!"},
			want:  "Hello, Go!\n",
		},
		{
			name:  "empty input",
			lines: []string{},
			want:  "",
		},
		{
			name:  "nil input",
			lines: nil,
			want:  "",
		},
		{
			name:  "blank lines",
			lines: []string{"First", "", "Third"},
			want:  "First\n\nThird\n",
		},
		{
			name:  "strings containing spaces",
			lines: []string{"  First  ", " Second "},
			want:  "  First  \n Second \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var writer strings.Builder

			err := WriteLines(&writer, tt.lines)
			if err != nil {
				t.Fatalf("WriteLines returned unexpected error: %v", err)
			}

			if got := writer.String(); got != tt.want {
				t.Errorf("WriteLines() produced %q; want %q", got, tt.want)
			}
		})
	}
}

func TestWriteLinesNilWriter(t *testing.T) {
	err := WriteLines(nil, []string{"Hello"})

	if err == nil {
		t.Fatal("expected an error for nil writer")
	}
}

type failingWriter struct{}

func (f failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

func TestWriteLinesWriterError(t *testing.T) {
	err := WriteLines(failingWriter{}, []string{"Hello"})

	if err == nil {
		t.Fatal("expected an error from failing writer")
	}
}

func TestReadFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "ordinary text",
			content: "Hello, Go!",
		},
		{
			name:    "multiple lines",
			content: "First\nSecond\nThird\n",
		},
		{
			name:    "empty file",
			content: "",
		},
		{
			name:    "content with spaces",
			content: "  Hello, Go!  \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.txt")

			if err := os.WriteFile(path, []byte(tt.content), 0644); err != nil {
				t.Fatalf("unable to create test file: %v", err)
			}

			got, err := ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile returned unexpected error: %v", err)
			}

			if got != tt.content {
				t.Errorf("ReadFile() = %q; want %q", got, tt.content)
			}
		})
	}
}

func TestReadFileMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")

	got, err := ReadFile(path)

	if err == nil {
		t.Fatal("expected an error for missing file")
	}

	if got != "" {
		t.Errorf("expected empty result for missing file; got %q", got)
	}
}

func TestReadFileDirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := ReadFile(dir)

	if err == nil {
		t.Fatal("expected an error when attempting to read a directory")
	}
}

func TestReadFileEmptyPath(t *testing.T) {
	_, err := ReadFile("")

	if err == nil {
		t.Fatal("expected an error for empty file path")
	}
}

func TestWriteFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "ordinary text",
			content: "Hello, Go!",
		},
		{
			name:    "multiple lines",
			content: "First\nSecond\nThird\n",
		},
		{
			name:    "empty content",
			content: "",
		},
		{
			name:    "content with spaces",
			content: "  Hello, Go!  \n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "output.txt")

			err := WriteFile(path, tt.content)
			if err != nil {
				t.Fatalf("WriteFile returned unexpected error: %v", err)
			}

			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("unable to read output file: %v", err)
			}

			if string(got) != tt.content {
				t.Errorf("file content = %q; want %q", string(got), tt.content)
			}
		})
	}
}

func TestWriteFileCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new-file.txt")

	err := WriteFile(path, "New content")
	if err != nil {
		t.Fatalf("WriteFile returned unexpected error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected file to be created: %v", err)
	}

	if info.IsDir() {
		t.Fatal("expected a file, got a directory")
	}
}

func TestWriteFileReplacesExistingContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.txt")

	if err := os.WriteFile(path, []byte("Old content that is longer"), 0644); err != nil {
		t.Fatalf("unable to create original file: %v", err)
	}

	err := WriteFile(path, "New")
	if err != nil {
		t.Fatalf("WriteFile returned unexpected error: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unable to read updated file: %v", err)
	}

	if string(got) != "New" {
		t.Errorf("file content = %q; want %q", string(got), "New")
	}
}

func TestWriteFileInvalidPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing-directory", "output.txt")

	err := WriteFile(path, "Hello")

	if err == nil {
		t.Fatal("expected an error for invalid path")
	}
}

func TestWriteFileDirectoryPath(t *testing.T) {
	dir := t.TempDir()

	err := WriteFile(dir, "Hello")

	if err == nil {
		t.Fatal("expected an error when writing to a directory path")
	}
}

func TestReadLinesDoesNotCloseReader(t *testing.T) {
	reader := &trackingReader{
		reader: strings.NewReader("First\nSecond\n"),
	}

	_, err := ReadLines(reader)
	if err != nil {
		t.Fatalf("ReadLines returned unexpected error: %v", err)
	}

	if reader.closed {
		t.Error("ReadLines should not close the supplied reader")
	}
}

func TestWriteLinesDoesNotCloseWriter(t *testing.T) {
	writer := &trackingWriter{}

	err := WriteLines(writer, []string{"First", "Second"})
	if err != nil {
		t.Fatalf("WriteLines returned unexpected error: %v", err)
	}

	if writer.closed {
		t.Error("WriteLines should not close the supplied writer")
	}
}

type trackingReader struct {
	reader io.Reader
	closed bool
}

func (r *trackingReader) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func (r *trackingReader) Close() error {
	r.closed = true
	return nil
}

type trackingWriter struct {
	builder strings.Builder
	closed  bool
}

func (w *trackingWriter) Write(p []byte) (int, error) {
	return w.builder.Write(p)
}

func (w *trackingWriter) Close() error {
	w.closed = true
	return nil
}
