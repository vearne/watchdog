package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"github.com/vearne/watchdog/internal/config"
)

// Result summarizes one full run.
type Result struct {
	Total   int
	Ran     int // action executed
	Skipped int // check non-zero
	Failed  int // check error, or action non-zero / timeout / error
}

type outcome int

const (
	outcomeSkipped outcome = iota
	outcomeRan
	outcomeCheckError
)

// Run executes all rules in order. Failures do not stop later rules.
func Run(cfg *config.Config) Result {
	res := Result{Total: len(cfg.Rules)}
	for _, rule := range cfg.Rules {
		o, err := executeRule(cfg.Shell, rule)
		switch o {
		case outcomeSkipped:
			res.Skipped++
			slog.Info("rule skipped", "rule", rule.Name, "reason", "check non-zero")
		case outcomeRan:
			res.Ran++
			if err != nil {
				res.Failed++
				slog.Error("action failed", "rule", rule.Name, "err", err)
			} else {
				slog.Info("action succeeded", "rule", rule.Name)
			}
		case outcomeCheckError:
			res.Failed++
			slog.Error("check failed", "rule", rule.Name, "err", err)
		}
	}
	return res
}

func executeRule(shell string, rule config.ResolvedRule) (outcome, error) {
	slog.Debug("running check", "rule", rule.Name, "timeout", rule.Timeout.String())

	checkCode, checkOut, checkErr := runShell(shell, rule.Check, rule.Timeout)
	if checkErr != nil && !isExitError(checkErr) {
		return outcomeCheckError, fmt.Errorf("check: %w; output=%q", checkErr, trimOut(checkOut))
	}
	if checkCode != 0 {
		slog.Debug("check non-zero", "rule", rule.Name, "exit_code", checkCode, "output", trimOut(checkOut))
		return outcomeSkipped, nil
	}

	slog.Info("check passed, running action", "rule", rule.Name)
	actionCode, actionOut, actionErr := runShell(shell, rule.Action, rule.Timeout)
	if actionErr != nil && !isExitError(actionErr) {
		return outcomeRan, fmt.Errorf("action: %w; output=%q", actionErr, trimOut(actionOut))
	}
	if actionCode != 0 {
		return outcomeRan, fmt.Errorf("action exit_code=%d output=%q", actionCode, trimOut(actionOut))
	}
	if strings.TrimSpace(actionOut) != "" {
		slog.Debug("action output", "rule", rule.Name, "output", trimOut(actionOut))
	}
	return outcomeRan, nil
}

func runShell(shell, script string, timeout time.Duration) (int, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 通过 stdin 传入脚本（sh -s），而不是 sh -c <script>。
	// 这样 shell 进程自身的命令行不包含脚本内容，
	// 避免 `pgrep -f xxx` 误匹配到执行检查的 shell 自己。
	cmd := exec.CommandContext(ctx, shell, "-s")
	cmd.Stdin = strings.NewReader(script)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	out := buf.String()

	if ctx.Err() == context.DeadlineExceeded {
		return -1, out, fmt.Errorf("timeout after %s", timeout)
	}
	if err == nil {
		return 0, out, nil
	}

	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), out, err
	}
	return -1, out, err
}

func isExitError(err error) bool {
	var ee *exec.ExitError
	return errors.As(err, &ee)
}

func trimOut(s string) string {
	s = strings.TrimSpace(s)
	const max = 512
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
