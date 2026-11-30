package explorer

import (
	"os"
	"testing"
	"time"
)

// TestMain lets a listing take as long as it needs before the tree goes on without it. With the
// real 30 ms, a listing slowed by the race detector or a busy machine would post its rows from
// its worker, and Fyne's test driver runs fyne.Do on that goroutine, at the same time as the
// test's own. TestSlowFolderShowsLoading puts the real wait back to test passing it.
func TestMain(m *testing.M) {
	syncWait = 10 * time.Second
	os.Exit(m.Run())
}
