package organizer

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func Organize(sourceDir string) error {
	return filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		
		if d.IsDir() || path == sourceDir {
			return nil
		}

		ext := filepath.Ext(path)
		if ext == "" {
			return nil
		}

		dirName := ext[1:]
		destDir := filepath.Join(sourceDir, dirName)

		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("Could not create directory %s: %w", destDir, err)
		}

		destPath := filepath.Join(destDir, filepath.Base(path))
		if err := os.Rename(path, destPath); err != nil {
			return fmt.Errorf("Could not move file %s to %s: %w ", path, destPath, err)
		}

		return nil

	})
}