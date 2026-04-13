package security

import "path/filepath"

func CleanRemotePath(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}
