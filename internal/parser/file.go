package parser

import (
	"bufio"
	"fmt"
	"os"
)

func StreamLinesFromFile(filePath string, linesChan chan<- []byte) error {
	defer close(linesChan)

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	const maxCapacity = 5 * 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(buf, maxCapacity)

	for scanner.Scan() {
		lineCopy := make([]byte, len(scanner.Bytes()))
		copy(lineCopy, scanner.Bytes())

		linesChan <- lineCopy
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error while scanning file: %w", err)
	}

	return nil
}
