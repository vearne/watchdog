package runner

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/vearne/watchdog/internal/config"
)

func TestRunCheckPassThenAction(t *testing.T) {
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "ok",
				Check:   "exit 0",
				Action:  "exit 0",
				Timeout: 5 * time.Second,
			},
		},
	}
	res := Run(cfg)
	if res.Ran != 1 || res.Skipped != 0 || res.Failed != 0 {
		t.Fatalf("result=%+v", res)
	}
}

func TestRunCheckFailSkipsAction(t *testing.T) {
	marker := t.TempDir() + "/should-not-exist"
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "skip",
				Check:   "exit 1",
				Action:  "touch " + marker,
				Timeout: 5 * time.Second,
			},
		},
	}
	res := Run(cfg)
	if res.Skipped != 1 || res.Ran != 0 || res.Failed != 0 {
		t.Fatalf("result=%+v", res)
	}
}

func TestRunActionFailureCounted(t *testing.T) {
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "fail-action",
				Check:   "exit 0",
				Action:  "exit 7",
				Timeout: 5 * time.Second,
			},
		},
	}
	res := Run(cfg)
	if res.Ran != 1 || res.Failed != 1 {
		t.Fatalf("result=%+v", res)
	}
}

func TestRunContinuesAfterFailure(t *testing.T) {
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "bad",
				Check:   "exit 0",
				Action:  "exit 1",
				Timeout: 5 * time.Second,
			},
			{
				Name:    "good",
				Check:   "exit 0",
				Action:  "exit 0",
				Timeout: 5 * time.Second,
			},
		},
	}
	res := Run(cfg)
	if res.Total != 2 || res.Ran != 2 || res.Failed != 1 {
		t.Fatalf("result=%+v", res)
	}
}

// pgrep -f 不应匹配到执行脚本的 shell 自己。
func TestRunPgrepFDoesNotMatchSelf(t *testing.T) {
	if _, err := exec.LookPath("pgrep"); err != nil {
		t.Skip("pgrep not available")
	}
	marker := t.TempDir() + "/started"
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "pgrep-self",
				Check:   "! pgrep -f watchdog_no_such_process_xyz >/dev/null",
				Action:  "touch " + marker,
				Timeout: 5 * time.Second,
			},
		},
	}
	res := Run(cfg)
	if res.Ran != 1 || res.Skipped != 0 || res.Failed != 0 {
		t.Fatalf("result=%+v", res)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("action did not run: %v", err)
	}
}

func TestRunTimeout(t *testing.T) {
	cfg := &config.Config{
		Shell: "/bin/sh",
		Rules: []config.ResolvedRule{
			{
				Name:    "timeout",
				Check:   "exit 0",
				Action:  "sleep 2",
				Timeout: 200 * time.Millisecond,
			},
		},
	}
	res := Run(cfg)
	if res.Failed != 1 {
		t.Fatalf("result=%+v", res)
	}
}
