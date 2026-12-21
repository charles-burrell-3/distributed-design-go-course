package inputoutput

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)


func ReadLines(reader io.Reader) ([]string, error) {
	if reader == nil {
		return nil, errors.New("reader is nil")
	}

	lines := []string{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func WriteLines(writer io.Writer, lines []string) error {
	if writer == nil{
		return errors.New("writer is nil")
	}
	for _,line := range lines{
		input := fmt.Sprintf("%s\n", line)
		_, err := writer.Write([]byte(input))
		if err != nil{
			return err	
		}	
	}
    return nil
}

func ReadFile(path string) (string, error) {
	if path == ""{
		return "", errors.New("file path is empty")	
	}
	content,err := os.ReadFile(path)
	if err != nil{
		return "", err
	}
    return string(content), nil
}

// WriteFile writes the supplied content to the specified file.
//
// Requirements:
// - Use the supplied file path.
// - Write the complete content to the file.
// - Create the file if it does not exist.
// - Replace the existing contents if the file already exists.
// - Use file permissions of 0644 when creating a new file.
// - Return an error if the file cannot be created or written.
// - Return nil when the write completes successfully.
func WriteFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}