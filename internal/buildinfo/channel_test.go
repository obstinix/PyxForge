package buildinfo

import "testing"

func TestChannel(t *testing.T) {
	for version, want := range map[string]string{
		"3.1.0": "", "3.1.0-beta.2": "Beta", "3.1.0-rc.1": "RC", "4.0.0-alpha": "Alpha", "3.1.0-dev": "", "3.1.0-dev.12": "",
	} {
		if got := Channel(version); got != want {
			t.Errorf("%s: %q, want %q", version, got, want)
		}
	}
}
