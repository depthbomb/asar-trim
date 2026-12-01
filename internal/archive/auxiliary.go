package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CheckAuxiliaryPath keeps hints and reports separate from an archive pair.
// The output or its parent directories may not exist yet.
func CheckAuxiliaryPath(name, archivePath string) error {
	if archivePath == "" {
		return nil
	}
	output, err := resolvedPath(name)
	if err != nil {
		return err
	}
	archive, err := resolvedPath(archivePath)
	if err != nil {
		return err
	}
	sidecar, err := resolvedPath(archivePath + ".unpacked")
	if err != nil {
		return err
	}

	rel, err := filepath.Rel(sidecar, output)
	insideSidecar := err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	if samePath(output, archive) || insideSidecar || samePath(output, journalPath(archive)) {
		return fmt.Errorf("auxiliary output %q overlaps archive %q", name, archivePath)
	}

	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("auxiliary output %q must be a regular file", name)
	}
	archiveInfo, err := os.Stat(archivePath)
	if err == nil && os.SameFile(info, archiveInfo) {
		return fmt.Errorf("auxiliary output %q aliases archive %q", name, archivePath)
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

func resolvedPath(name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	for parent := abs; ; parent = filepath.Dir(parent) {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			tail, err := filepath.Rel(parent, abs)
			if err != nil {
				return "", err
			}
			return filepath.Join(resolved, tail), nil
		}
		if !os.IsNotExist(err) || filepath.Dir(parent) == parent {
			return "", err
		}
	}
}
