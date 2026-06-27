package config

import "os"

func osWriteFile(path string, content []byte) error {
	return os.WriteFile(path, content, 0o644)
}

func osReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
