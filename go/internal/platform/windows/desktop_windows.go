//go:build windows

package windows

import (
	"golang.org/x/sys/windows"
)

// DesktopDirectories lists the built-in directories whose shortcuts and
// programs the launcher scans beyond the Start menu: the user's Desktop and
// the common (all-users) Desktop. Folders that fail to resolve are skipped.
func DesktopDirectories() []string {
	folders := []*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop}
	var directories []string
	for _, folder := range folders {
		if path, err := windows.KnownFolderPath(folder, 0); err == nil && path != "" {
			directories = append(directories, path)
		}
	}
	return directories
}
