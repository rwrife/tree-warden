package discovery

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Repositories finds outermost Git working directories beneath root.
func Repositories(root string) ([]string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var repositories []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}
		marker := filepath.Join(path, ".git")
		if _, err := os.Stat(marker); err == nil {
			repositories = append(repositories, path)
			return filepath.SkipDir
		} else if !os.IsNotExist(err) {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(repositories)
	return repositories, nil
}
