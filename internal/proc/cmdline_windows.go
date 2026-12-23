package proc

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// CommandLine is the command line that starts path with args. A batch file, which npm's
// launchers are (tsx.cmd), is run by cmd.exe, and cmd takes an & outside quotes for the end of the
// command and runs what follows: a file in a folder named R&D would do that. What cmd reads
// that way is quoted. cmd is named here rather than left to Windows, which starts it for a batch
// file with quotes of its own that end these.
func CommandLine(path string, args []string) string {
	if !batch(path) {
		return windows.ComposeCommandLine(append([]string{path}, args...))
	}
	out := []string{`"` + path + `"`} // a file's name holds no quote
	for _, a := range args {
		if a != "" && !strings.ContainsAny(a, " \t\n\v\"&|<>^()%") {
			out = append(out, a)
			continue
		}
		// A quote is doubled, which cmd and the program both read as one; a backslash before the
		// closing quote is doubled for the program.
		body := strings.TrimRight(a, `\`)
		end := a[len(body):]
		out = append(out, `"`+strings.ReplaceAll(body, `"`, `""`)+end+end+`"`)
	}
	// With /s, cmd takes off the outer quotes and nothing else; /d skips the user's AutoRun.
	return `"` + cmdExe() + `" /d /s /c "` + strings.Join(out, " ") + `"`
}

func cmdExe() string {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "cmd.exe"
	}
	return filepath.Join(dir, "cmd.exe")
}

func batch(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".cmd" || ext == ".bat"
}
