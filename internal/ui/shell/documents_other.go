//go:build !windows

package shell

// documentsFolder is the Documents folder in the user's home.
func documentsFolder() (string, error) { return homeDocuments() }
