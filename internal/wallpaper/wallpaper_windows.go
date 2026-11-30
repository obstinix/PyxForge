package wallpaper

import "golang.org/x/sys/windows/registry"

// path reads HKCU\Control Panel\Desktop\WallPaper, where Windows keeps the current picture's
// file (a slideshow keeps its current one there too).
func path() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("WallPaper")
	if err != nil {
		return ""
	}
	return v
}
