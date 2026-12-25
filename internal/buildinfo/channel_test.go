package buildinfo

import "testing"

// TestFriendly: the version as it is shown to people.
func TestFriendly(t *testing.T) {
	for version, want := range map[string]string{
		"3.2.0-beta.1": "3.2 Beta", "3.2.0-beta.2": "3.2 Beta 2", "3.2.0-rc.1": "3.2 RC", "3.2.0": "3.2", "3.2.1": "3.2.1",
		"3.2.0-dev": "3.2 Dev", "3.2.0-dev.12": "3.2 Dev", "3.2.0-dev+1a2b3c4": "3.2 Dev", "4.0.0": "4.0",
	} {
		if got := FriendlyOf(version); got != want {
			t.Errorf("%s: %q, want %q", version, got, want)
		}
	}
}

func TestChannel(t *testing.T) {
	for version, want := range map[string]string{
		"3.1.0": "", "3.1.0-beta.2": "Beta", "3.1.0-rc.1": "RC", "4.0.0-alpha": "Alpha", "3.1.0-dev": "", "3.1.0-dev.12": "",
	} {
		if got := Channel(version); got != want {
			t.Errorf("%s: %q, want %q", version, got, want)
		}
	}
}
