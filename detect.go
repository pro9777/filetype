package filetype

import (
	"errors"
	"os"
)

// DetectFormat определяет формат файла по magic bytes
func DetectFormat(path string) (Format, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrFileNotFound
		}
		return "", ErrCannotReadHeader
	}
	defer f.Close()

	buf := make([]byte, 32)
	n, err := f.Read(buf)
	if err != nil || n < 12 {
		return "", ErrCannotReadHeader
	}

	kind, err := Match(buf[:n])
	if err != nil {
		return "", err
	}

	return kind.Format, nil
}
