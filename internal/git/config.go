package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Global settings (Phase 14, Settings › Source Control): the user's own Git configuration,
// read and written as `git config --global` does, so a terminal, another editor and PyxForge
// agree. Only the keys Settings shows are touched; the file's other contents never change.

// Identity and first-branch keys Settings › Source Control edits.
const (
	KeyUserName      = "user.name"
	KeyUserEmail     = "user.email"
	KeyDefaultBranch = "init.defaultBranch"
)

// globalRepo runs Git outside any repository: in the home folder, which `--global` ignores.
func globalRepo() *Repo {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return &Repo{Root: home}
}

// GlobalConfig is key's value in the user's Git configuration, or "" when it is not set.
func GlobalConfig(ctx context.Context, key string) (string, error) {
	out, err := globalRepo().exec(ctx, nil, nil, "config", "--global", "--get", key)
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return "", nil // not set
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// SetGlobalConfig sets key in the user's Git configuration; "" removes it.
func SetGlobalConfig(ctx context.Context, key, value string) error {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "\n\r") {
		return errors.New("a Git setting is one line")
	}
	if value == "" {
		_, err := globalRepo().exec(ctx, nil, nil, "config", "--global", "--unset", key)
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 5 {
			return nil // it was not set
		}
		return err
	}
	_, err := globalRepo().exec(ctx, nil, nil, "config", "--global", "--", key, value)
	return err
}
