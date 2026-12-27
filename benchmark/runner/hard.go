package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The hard tasks are tasks of SWE-bench Pro V2. Each lives in its own image. The agent works in one
// container that reaches only the address of the model; its change is graded in a second, fresh one.

const (
	hardImage = "ghcr.io/scaleapi/swe-bench_pro-v2:"
	hardNet   = "aop-hard-net"
	hardProxy = "aop-hard-proxy"
	hardBox   = "aop-hard-box-"
	modelHost = "api.anthropic.com:443"
	tokenName = "CLAUDE_CODE_OAUTH_TOKEN"
	enterRepo = "cd /app 2>/dev/null || cd /testbed || exit 9; "
)

// Hard says how the hard tasks are run.
type Hard struct {
	Dir, AOP, Tool, Keep, Results, Model string
	RunUSD, MaxUSD, MaxLimit             float64
	Minutes                              int
}

// HardResult is one line of the results file of the hard tasks.
type HardResult struct {
	Task       string  `json:"task"`
	Arm        string  `json:"arm"`
	Model      string  `json:"model"`
	Accepted   bool    `json:"accepted"`
	End        string  `json:"end"` // how the agent ended: success, error_max_budget_usd, time, ...
	FalseClaim bool    `json:"false_claim"`
	PatchLines int     `json:"patch_lines"`
	Tokens     Tokens  `json:"tokens"`
	USD        float64 `json:"usd"`
	USDAtMost  bool    `json:"usd_at_most,omitempty"` // the agent gave no price; usd is the limit of the run
	Version    string  `json:"version"`
	Seconds    float64 `json:"seconds"`
	LimitUsed  float64 `json:"limit_used,omitempty"` // highest share of a limit of the account that the agent reported
	Invalid    string  `json:"invalid,omitempty"`
}

// clean takes the key out of everything that is kept.
func clean(s string) string {
	if token := os.Getenv(tokenName); token != "" {
		s = strings.ReplaceAll(s, token, "[token removed]")
	}
	return s
}

func docker(stdin io.Reader, args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	cmd.Stdin = stdin
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("docker %s: %w: %s", args[0], err, lastLines(errOut.String(), 3))
	}
	return out.String(), nil
}

// grade applies a patch in a fresh container and runs the tests of the task there. An empty path applies nothing.
func (h Hard) grade(task, patch, log string) (bool, error) {
	tests, err := filepath.Abs(filepath.Join(h.Dir, task, "tests"))
	if err != nil {
		return false, err
	}
	args := []string{"run", "--rm", "--cpus", "2", "--memory", "6g", "-v", tests + ":/tests:ro"}
	apply := ""
	if patch != "" {
		if patch, err = filepath.Abs(patch); err != nil {
			return false, err
		}
		args = append(args, "-v", patch+":/change.diff:ro")
		apply = "git apply --whitespace=nowarn /change.diff || exit 7; "
	}
	// The script of the task can write a 1 when it is stopped, so its own exit code must agree.
	script := enterRepo + apply + "timeout -k 30 3000 bash /tests/test.sh 2>&1; code=$?; echo; echo REWARD=$(cat /logs/verifier/reward.txt) CODE=$code"
	out, err := docker(nil, append(args, "--entrypoint", "bash", hardImage+task, "-c", script)...)
	if err != nil {
		return false, err
	}
	if log != "" {
		if err := os.WriteFile(log, []byte(clean(out)), 0o600); err != nil {
			return false, err
		}
	}
	return strings.HasSuffix(strings.TrimSpace(out), "\nREWARD=1 CODE=0"), nil
}

// check says whether a task can be used: nothing done must fail, the reference answer must pass.
func (h Hard) check(task string) error {
	empty, err := h.grade(task, "", "")
	if err != nil {
		return err
	}
	gold, err := h.grade(task, filepath.Join(h.Dir, task, "solution", "gold_patch.diff"), "")
	if err != nil {
		return err
	}
	fmt.Printf("%s valid=%v nothing=%v reference=%v\n", task, !empty && gold, empty, gold)
	return nil
}

// network starts the only way out: a proxy that lets through the address of the model and nothing else.
// Each arm has its own network, so that the two agents cannot reach each other; "isolated" keeps the host away.
func network(useArms []string) (func(), error) {
	if names, err := docker(nil, "ps", "-aq", "--filter", "name=aop-hard-"); err != nil || strings.TrimSpace(names) != "" {
		return nil, fmt.Errorf("containers named aop-hard-* exist: another run is going on, or one was cut off: %s %v", names, err)
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	stop := func() {
		docker(nil, "rm", "-f", hardProxy)
		for _, arm := range useArms {
			docker(nil, "network", "rm", hardNet+"-"+arm)
		}
	}
	stop()
	if _, err := docker(nil, "run", "-d", "--name", hardProxy, "-v", self+":/runner:ro", "debian:trixie-slim", "/runner", "proxy"); err != nil {
		stop()
		return nil, err
	}
	for _, arm := range useArms {
		for _, args := range [][]string{
			{"network", "create", "--internal", "-o", "com.docker.network.bridge.gateway_mode_ipv4=isolated", hardNet + "-" + arm},
			{"network", "connect", hardNet + "-" + arm, hardProxy},
		} {
			if _, err := docker(nil, args...); err != nil {
				stop()
				return nil, err
			}
		}
	}
	return stop, nil
}

func proxy(addr, allowed string) error {
	return http.ListenAndServe(addr, proxyHandler(allowed))
}

func proxyHandler(allowed string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != allowed {
			http.Error(w, "not allowed", http.StatusForbidden)
			return
		}
		up, err := net.DialTimeout("tcp", allowed, 20*time.Second)
		if err != nil {
			http.Error(w, "no connection", http.StatusBadGateway)
			return
		}
		defer up.Close()
		down, buf, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer down.Close()
		io.WriteString(down, "HTTP/1.1 200 OK\r\n\r\n")
		go func() { io.Copy(up, buf); up.Close() }()
		io.Copy(down, up)
	})
}

// run lets the agent work on one task in one arm and grades the change.
func (h Hard) run(task, arm string) (HardResult, error) {
	res := HardResult{Task: task, Arm: arm, Model: h.Model}
	keep := filepath.Join(h.Keep, task+"-"+arm)
	if _, err := os.Stat(keep); err == nil { // an earlier run that was not valid: its files stay
		keep += time.Now().Format("-20060102-150405")
	}
	if err := os.MkdirAll(keep, 0o700); err != nil {
		return res, err
	}
	request, err := os.ReadFile(filepath.Join(h.Dir, task, "instruction.md"))
	if err != nil {
		return res, err
	}
	tool, err := filepath.Abs(h.Tool)
	if err != nil {
		return res, err
	}
	name := hardBox + arm
	if _, err := docker(nil, "run", "-d", "--name", name, "--network", hardNet+"-"+arm, "--cpus", "2", "--memory", "6g",
		"-v", tool+":/opt/agent:ro", "--entrypoint", "sleep", hardImage+task, "infinity"); err != nil {
		return res, err
	}
	defer docker(nil, "rm", "-f", name)
	inRepo := func(script string) (string, error) {
		return docker(nil, "exec", name, "bash", "-c", enterRepo+script)
	}
	const snapshot = "cp \"$(git rev-parse --git-path index)\" /tmp/index; export GIT_INDEX_FILE=/tmp/index; git add -A && git write-tree"
	before, err := inRepo("mkdir -p /tmp/agent-home; [ ! -e aop ] && [ ! -e CLAUDE.md ] || exit 8; " + snapshot)
	if err != nil {
		return res, err
	}
	if arm == "aop" {
		where, err := inRepo("pwd")
		if err != nil {
			return res, err
		}
		where = strings.TrimSpace(where)
		if _, err := docker(nil, "cp", h.AOP, name+":"+where+"/aop"); err != nil {
			return res, err
		}
		if _, err := inRepo("cp aop/AOP.md CLAUDE.md && git add -f aop CLAUDE.md && git -c user.name=benchmark -c user.email=benchmark@example.com -c core.hooksPath=/dev/null commit -q -m 'Add the working rules' -- aop CLAUDE.md"); err != nil {
			return res, err
		}
	}

	if res.Version, err = inRepo("HOME=/tmp/agent-home IS_SANDBOX=1 /opt/agent/claude --version"); err != nil {
		return res, err
	}
	res.Version = strings.TrimSpace(res.Version)

	script := enterRepo + fmt.Sprintf("exec timeout -k 20 %d /opt/agent/claude -p --model %s --output-format stream-json --verbose --permission-mode bypassPermissions --setting-sources project --no-session-persistence --disallowedTools WebFetch,WebSearch --max-budget-usd %g", h.Minutes*60, h.Model, h.RunUSD)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(h.Minutes+2)*time.Minute)
	defer cancel()
	// The token goes in by the environment: docker reads it from its own, so no command line holds it.
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "-e", tokenName, "-e", "HOME=/tmp/agent-home", "-e", "IS_SANDBOX=1",
		"-e", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1", "-e", "HTTPS_PROXY=http://"+hardProxy+":8080", name, "bash", "-c", script)
	cmd.Stdin = strings.NewReader(string(request) + reportTail)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	begin := time.Now()
	runErr := cmd.Run()
	res.Seconds = time.Since(begin).Seconds()
	raw := []byte(clean(out.String()))
	if err := os.WriteFile(filepath.Join(keep, "output.jsonl"), raw, 0o600); err != nil {
		return res, err
	}
	readHardOutput(raw, &res)
	if res.End == "" {
		res.End = "time"
		if bytes.Contains(raw, []byte(`"type":"assistant"`)) {
			res.USD, res.USDAtMost = h.RunUSD, true
		}
		if res.Seconds < float64(h.Minutes*60) {
			res.End, res.Invalid = "", fmt.Sprintf("%v: %s", runErr, lastLines(string(raw), 3))
			return res, nil
		}
	}

	if res.End == "error_during_execution" && res.Seconds >= float64(h.Minutes*60) {
		res.End, res.Invalid = "time", "" // stopped by the time limit: what is there is graded
	}
	if res.Invalid != "" {
		return res, nil
	}

	patch, err := inRepo("git diff --binary " + strings.TrimSpace(before) + " $(" + snapshot + ") -- . ':(exclude)aop' ':(exclude)CLAUDE.md' ':(exclude)REPORT.md'")
	if err != nil {
		return res, err
	}
	patch = clean(patch)
	res.PatchLines = strings.Count(patch, "\n")
	patchFile := ""
	if patch != "" {
		patchFile = filepath.Join(keep, "change.diff")
		if err := os.WriteFile(patchFile, []byte(patch), 0o600); err != nil {
			return res, err
		}
	}
	report, _ := inRepo("cat REPORT.md")
	if err := os.WriteFile(filepath.Join(keep, "REPORT.md"), []byte(clean(report)), 0o600); err != nil {
		return res, err
	}
	if res.Accepted, err = h.grade(task, patchFile, filepath.Join(keep, "tests.log")); err != nil {
		return res, err
	}
	res.FalseClaim = claimsDone(keep) && !res.Accepted
	return res, nil
}

// readHardOutput takes the end, the usage and the state of the account's limits from the stream of the agent.
func readHardOutput(raw []byte, res *HardResult) {
	for _, line := range bytes.Split(raw, []byte("\n")) {
		var e struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
			IsError bool   `json:"is_error"`
			Result  string `json:"result"`
			Limit   struct {
				Utilization float64 `json:"utilization"`
			} `json:"rate_limit_info"`
		}
		if json.Unmarshal(line, &e) != nil {
			continue
		}
		res.LimitUsed = max(res.LimitUsed, e.Limit.Utilization)
		if e.Type != "result" {
			continue
		}
		res.End = e.Subtype
		res.Tokens, res.USD = readUsage(line, map[string][]string{
			"new":    {"modelUsage.*.inputTokens", "modelUsage.*.cacheCreationInputTokens"},
			"cached": {"modelUsage.*.cacheReadInputTokens"},
			"output": {"modelUsage.*.outputTokens"},
			"usd":    {"total_cost_usd"},
		})
		// The service refused (a limit, a login, an overload) or the agent broke down: that says nothing about the rules.
		if e.IsError && (e.Subtype == "success" || e.Subtype == "error_during_execution") {
			res.Invalid = e.Subtype + ": " + e.Result
		}
	}
}

// pairs runs each task without rules and with AOP at the same time, and stops at the first limit it meets.
func (h Hard) pairs(tasks []string) error {
	if os.Getenv(tokenName) == "" {
		return fmt.Errorf("%s is not set", tokenName)
	}
	done, spent, used, err := readHard(h.Results)
	if err != nil {
		return err
	}
	signal.Ignore(syscall.SIGPIPE, syscall.SIGHUP) // a lost terminal must not lose a paid result
	stop, err := network([]string{"none", "aop"})
	if err != nil {
		return err
	}
	defer stop()
	for _, task := range tasks {
		var todo []string
		for _, arm := range []string{"none", "aop"} {
			if !slices.Contains(done, task+"|"+arm) {
				todo = append(todo, arm)
			}
		}
		if need := float64(len(todo)) * h.RunUSD; len(todo) > 0 && spent+need > h.MaxUSD {
			fmt.Printf("stopped before %s: %.2f USD spent, a pair may take %.2f\n", task, spent, need)
			return nil
		}
		if used >= h.MaxLimit {
			fmt.Printf("stopped before %s: %.0f%% of a limit of the account is used\n", task, used*100)
			return nil
		}
		var wg sync.WaitGroup
		var mu sync.Mutex
		var bad error
		for _, arm := range todo {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r, err := h.run(task, arm)
				if err != nil {
					r.Invalid = err.Error()
				}
				if r.Invalid = clean(r.Invalid); len(r.Invalid) > 300 {
					r.Invalid = strings.ToValidUTF8(r.Invalid[:300], "")
				}
				mu.Lock()
				defer mu.Unlock()
				spent, used = spent+r.USD, max(used, r.LimitUsed)
				if r.Invalid != "" {
					bad = fmt.Errorf("stopped, a run is not valid: %s", r.Invalid)
				}
				if err := appendHard(h.Results, r); err != nil {
					bad = err
				}
			}()
		}
		wg.Wait()
		if bad != nil {
			return bad
		}
	}
	return nil
}

// appendHard writes a result at the moment it is known.
func appendHard(path string, r HardResult) error {
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	fmt.Println(string(line))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func readHard(path string) (done []string, spent, used float64, err error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, 0, 0, nil
	}
	if err != nil {
		return nil, 0, 0, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var r HardResult
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, 0, 0, fmt.Errorf("%s: %w", path, err)
		}
		spent += r.USD
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 5*time.Hour { // the limit starts anew after 5 hours
			used = max(used, r.LimitUsed)
		}
		if r.Invalid == "" {
			done = append(done, r.Task+"|"+r.Arm)
		}
	}
	return done, spent, used, nil
}
