package workflowcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOfflineJobRunsTheWholeSuite checks that CI keeps its offline job (Phase 16): the whole
// suite, `go test ./...`, run through offline-test.sh, which cuts the network and proves the cut
// before running anything. A job that ran part of the suite, or ran it with the network up,
// would let a test that needs the internet pass.
func TestOfflineJobRunsTheWholeSuite(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ci := string(data)
	start := strings.Index(ci, "\n  offline:\n")
	if start < 0 {
		t.Fatal("ci.yml has no offline job")
	}
	job := ci[start+1:]
	if end := strings.Index(job[len("  offline:\n"):], "\n  "+"# "); end >= 0 {
		job = job[:len("  offline:\n")+end]
	}
	var cut string
	for _, line := range strings.Split(job, "\n") {
		if strings.Contains(line, "offline-test.sh") {
			cut = line
		}
	}
	switch {
	case cut == "":
		t.Fatal("the offline job does not run its tests through .github/scripts/offline-test.sh")
	case !strings.Contains(cut, "go test") || !strings.Contains(cut, "./..."):
		t.Errorf("the offline job does not run the whole suite with the network cut: %s", strings.TrimSpace(cut))
	case strings.Contains(cut, "-run ") || strings.Contains(cut, "-short"):
		t.Errorf("the offline job runs only part of the suite: %s", strings.TrimSpace(cut))
	}

	script, err := os.ReadFile(filepath.Join("..", "..", ".github", "scripts", "offline-test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"unshare", "ip link set lo up", "proxy.golang.org", "GOPROXY=off"} {
		if !strings.Contains(string(script), want) {
			t.Errorf("offline-test.sh no longer has %q: the cut, loopback, the proof or Go kept off the network", want)
		}
	}
}
