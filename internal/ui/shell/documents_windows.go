package shell

import "golang.org/x/sys/windows"

// documentsFolder is the user's Documents, wherever Windows has them (OneDrive moves them). A
// process that was given another home folder keeps to that.
func documentsFolder() (string, error) {
	profile, err := windows.KnownFolderPath(windows.FOLDERID_Profile, windows.KF_FLAG_DEFAULT)
	if err != nil || !inHome(profile) {
		return homeDocuments()
	}
	if dir, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DEFAULT); err == nil && dir != "" {
		return dir, nil
	}
	return homeDocuments()
}
