package corpus

import (
	"bufio"
	"io"
	"os"
)

// Load reads a single paragraph from the file at path.
func Load(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	para, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	return para, nil
}
