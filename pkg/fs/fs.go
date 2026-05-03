package fs

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func SaveFile(fileReader io.Reader, filename string) error {
	if fileReader == nil {
		return errors.New("file is empty")
	}
	if filename == "" {
		return errors.New("filename to create is empty")
	}

	dst, err := os.Create("./public/uploads/product/" + filename)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, fileReader); err != nil {
		return fmt.Errorf("save file: %w", err)
	}
	return nil
}

func DeleteFile(filename string) error {
	if filename == "" {
		return errors.New("filename to delete is empty")
	}
	if err := os.Remove("./public/uploads/product/" + filename); err != nil {
		return fmt.Errorf("delete file on fs: %w", err)
	}
	return nil
}
