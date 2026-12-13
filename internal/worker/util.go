package worker

import (
	"os"
)

func readAll(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

func removeFile(path string) error {
	return os.Remove(path)
}
