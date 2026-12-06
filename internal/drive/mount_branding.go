//go:build (darwin && macfuse && cgo) || (windows && winfsp && !cgo)

package drive

import (
	"os"
	"path/filepath"
)

func temporaryVolumeIcon(extension string, icon []byte) (string, func(), error) {
	dir, err := os.MkdirTemp("", "freesync-icon-")
	if err != nil {
		return "", func() {}, err
	}
	path := filepath.Join(dir, "FreeSync"+extension)
	cleanup := func() {
		_ = os.Remove(path)
		_ = os.Remove(dir)
	}
	if err := os.WriteFile(path, icon, 0o600); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return path, cleanup, nil
}
