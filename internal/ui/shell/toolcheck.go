package shell

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// checkTools detects the toolchain off the UI thread, as `pyxforge doctor` does, and reports
// it in the status bar and the Log. With notify it also posts a summary notification, for
// when the user asked.
func (s *Shell) checkTools(notify bool) { s.detectTools(s.recheckProbe(), notify) }

// recheckProbe is the detection that asks every tool again.
func (s *Shell) recheckProbe() func(context.Context) []toolchain.Status {
	if s.recheck != nil {
		return s.recheck
	}
	return s.probe
}

// detectTools runs probe off the UI thread and applies what it finds.
func (s *Shell) detectTools(probe func(context.Context) []toolchain.Status, notify bool) {
	if probe == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		st := probe(ctx)
		s.dispatch(func() { s.applyTools(st, notify) })
	}()
}

// applyTools records detected tools. It runs on the UI thread.
func (s *Shell) applyTools(st []toolchain.Status, notify bool) {
	s.tools = st
	var missing []string
	for _, t := range st {
		switch {
		case !t.Found() && t.Tool.Optional:
			s.logf("%s: not found (optional). Install: %s", t.Tool.Label, t.Hint())
		case !t.Found():
			s.logf("%s: not found. Install: %s", t.Tool.Label, t.Hint())
			missing = append(missing, t.Tool.Label)
		case t.Err != nil:
			s.logf("%s: %s, version unknown (%v)", t.Tool.Label, t.Path, t.Err)
		default:
			s.logf("%s %s: %s", t.Tool.Label, t.Version, t.Path)
		}
	}
	if s.setup != nil {
		s.setup.render()
	}
	s.firstRunSetup(st)
	if !notify {
		return
	}
	if len(missing) == 0 {
		s.Notify(notifications.Success, "Toolchain ready", fmt.Sprintf("All required tools found (%d checked).", len(st)))
	} else {
		s.Notify(notifications.Warning, "Tools missing", strings.Join(missing, ", ")+". Tools: Doctor… shows what each is for and how to get it.")
	}
}
