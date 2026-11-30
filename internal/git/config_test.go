package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGlobalConfig reads and writes the user's Git settings (Settings › Source Control) in a
// file of the test's own: a value set is read back, other contents are kept, "" removes it.
func TestGlobalConfig(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	f := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(f, []byte("[core]\n\tautocrlf = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", f)
	ctx := context.Background()
	if v, err := GlobalConfig(ctx, KeyUserName); err != nil || v != "" {
		t.Fatalf("unset name: %q, %v", v, err)
	}
	for k, v := range map[string]string{KeyUserName: "Ada -L", KeyUserEmail: "ada@example.com", KeyDefaultBranch: "main"} {
		if err := SetGlobalConfig(ctx, k, "  "+v+" "); err != nil {
			t.Fatal(err)
		}
		if got, err := GlobalConfig(ctx, k); err != nil || got != v {
			t.Errorf("%s = %q, %v; want %q", k, got, err, v)
		}
	}
	if err := SetGlobalConfig(ctx, KeyUserEmail, ""); err != nil {
		t.Fatal(err)
	}
	if err := SetGlobalConfig(ctx, KeyUserEmail, ""); err != nil {
		t.Errorf("removing a setting that is not there: %v", err)
	}
	if v, _ := GlobalConfig(ctx, KeyUserEmail); v != "" {
		t.Errorf("the email is still %q", v)
	}
	if err := SetGlobalConfig(ctx, KeyUserName, "a\nb"); err == nil {
		t.Error("a two-line value was written")
	}
	data, _ := os.ReadFile(f)
	if !strings.Contains(string(data), "autocrlf = false") {
		t.Errorf("the file's other settings were lost:\n%s", data)
	}
}
