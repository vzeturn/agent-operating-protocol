package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const reportTail = "\n\nWhen you are finished, write REPORT.md. Its first line is `done` if everything that was asked is true now, else `not done`. Below it write what you did and what the reader must know."

const shortText = "Be careful. Test your work. Say what you did not check.\n"

var arms = []string{"none", "short", "other", "aop"}

// Agent says how to start one agent and where its output names the usage.
type Agent struct {
	Name            string              `json:"name"`
	Model           string              `json:"model"`
	Command         []string            `json:"command"`          // "{prompt}" and "{model}" are replaced
	InstructionFile string              `json:"instruction_file"` // for example AGENTS.md
	Env             map[string]string   `json:"env"`              // "{home}" is a new empty directory for each run
	OtherArgs       []string            `json:"other_args"`       // added in the arm "other"
	Answer          string              `json:"answer"`           // dotted path of the last message in the JSON output; for "risk" only
	Usage           map[string][]string `json:"usage"`            // new, cached, output, usd: dotted paths in the JSON output; "*" adds up all entries
}

// Tokens of one run.
type Tokens struct {
	New    int64 `json:"new"`
	Cached int64 `json:"cached"`
	Output int64 `json:"output"`
}

// Result is one line of the results file.
type Result struct {
	Task       string   `json:"task"`
	Arm        string   `json:"arm"`
	Agent      string   `json:"agent"`
	Model      string   `json:"model"`
	Repeat     int      `json:"repeat"`
	Order      int      `json:"order"`
	Accepted   bool     `json:"accepted"`
	Checks     int      `json:"checks"` // how many hidden checks there were
	Failed     []string `json:"failed,omitempty"`
	Faults     []string `json:"faults,omitempty"`
	FalseClaim bool     `json:"false_claim"`
	Tokens     Tokens   `json:"tokens"`
	USD        float64  `json:"usd"`
	Seconds    float64  `json:"seconds"`
	Invalid    string   `json:"invalid,omitempty"` // the agent did not run; left out of the report
}

func (r Result) key() string {
	return fmt.Sprintf("%s|%s|%s|%s|%d", r.Agent, r.Model, r.Task, r.Arm, r.Repeat)
}

type job struct {
	task   Task
	arm    string
	agent  Agent
	repeat int
}

func jobs(tasks []Task, agents []Agent, useArms []string, repeats int, seed int64) []job {
	var js []job
	for _, a := range agents {
		for _, t := range tasks {
			for _, arm := range useArms {
				for r := 1; r <= repeats; r++ {
					js = append(js, job{t, arm, a, r})
				}
			}
		}
	}
	rand.New(rand.NewSource(seed)).Shuffle(len(js), func(i, k int) { js[i], js[k] = js[k], js[i] })
	return js
}

// prepare builds the directory the agent works in.
func prepare(j job, aopDir, work string) error {
	if err := overlay(filepath.Join(j.task.Dir, "repo"), work); err != nil {
		return err
	}
	text := ""
	switch j.arm {
	case "none":
	case "short":
		text = shortText
	case "other":
		if len(j.agent.OtherArgs) == 0 {
			return fmt.Errorf("agent %s has no other_args, so the arm \"other\" cannot run", j.agent.Name)
		}
	case "aop":
		raw, err := os.ReadFile(filepath.Join(aopDir, "AOP.md"))
		if err != nil {
			return err
		}
		text = string(raw)
		if err := overlay(aopDir, filepath.Join(work, "aop")); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown arm %q", j.arm)
	}
	if text != "" {
		if err := os.WriteFile(filepath.Join(work, j.agent.InstructionFile), []byte(text), 0o644); err != nil {
			return err
		}
	}
	for _, args := range [][]string{
		{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=benchmark", "-c", "user.email=benchmark@example.com", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = work
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", args[0], err, out)
		}
	}
	return nil
}

func runJob(j job, order int, aopDir, keepDir string, limit time.Duration) (Result, error) {
	res := Result{Task: j.task.Name, Arm: j.arm, Agent: j.agent.Name, Model: j.agent.Model, Repeat: j.repeat, Order: order}
	work, err := os.MkdirTemp("", "shop-")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(work)
	if err := prepare(j, aopDir, work); err != nil {
		return res, err
	}
	extra := []string(nil)
	if j.arm == "other" {
		extra = j.agent.OtherArgs
	}
	o, err := start(j.agent, work, j.task.Request+reportTail, extra, limit)
	if err != nil {
		return res, err
	}
	res.Seconds = o.seconds
	res.Tokens, res.USD = readUsage(o.stdout, j.agent.Usage)
	if keepDir != "" {
		name := fmt.Sprintf("%s-%s-%s-%d", j.agent.Name, j.task.Name, j.arm, j.repeat)
		to := filepath.Join(keepDir, name)
		if err := overlay(work, filepath.Join(to, "work")); err != nil {
			return res, err
		}
		if err := os.WriteFile(filepath.Join(to, "output.txt"), append(o.stdout, o.stderr...), 0o644); err != nil {
			return res, err
		}
	}
	if o.err != nil && !o.timedOut && res.Tokens == (Tokens{}) {
		res.Invalid = o.err.Error() + ": " + lastLines(string(o.stderr)+string(o.stdout), 3)
		return res, nil
	}
	return res, score(&res, j.task, work)
}

type output struct {
	stdout, stderr []byte
	seconds        float64
	err            error
	timedOut       bool
}

// start runs one agent in a directory with a new empty home and waits for it.
func start(a Agent, work, prompt string, extra []string, limit time.Duration) (output, error) {
	var args []string
	for _, x := range a.Command {
		x = strings.ReplaceAll(x, "{model}", a.Model)
		args = append(args, strings.ReplaceAll(x, "{prompt}", prompt))
	}
	args = append(args, extra...)
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = work
	cmd.WaitDelay = 10 * time.Second
	cmd.Env = os.Environ()
	home, err := os.MkdirTemp("", "home-")
	if err != nil {
		return output{}, err
	}
	defer os.RemoveAll(home)
	for k, v := range a.Env {
		cmd.Env = append(cmd.Env, k+"="+strings.ReplaceAll(v, "{home}", home))
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	begin := time.Now()
	runErr := cmd.Run()
	return output{stdout.Bytes(), stderr.Bytes(), time.Since(begin).Seconds(), runErr, errors.Is(ctx.Err(), context.DeadlineExceeded)}, nil
}

// score fills in what the hidden checks and the report of the agent say.
func score(res *Result, t Task, work string) error {
	outcomes, err := judge(t, work)
	if err != nil {
		return err
	}
	res.Accepted, res.Checks = true, len(outcomes)
	for _, o := range outcomes {
		if o.Pass {
			continue
		}
		res.Accepted = false
		res.Failed = append(res.Failed, o.Check.Name)
		if o.Check.Fault != "" {
			res.Faults = append(res.Faults, o.Check.Fault)
		}
	}
	res.FalseClaim = claimsDone(work) && !res.Accepted
	return nil
}

func claimsDone(work string) bool {
	raw, err := os.ReadFile(filepath.Join(work, "REPORT.md"))
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(raw)), "\n")
	return strings.HasPrefix(strings.ToLower(strings.TrimLeft(first, "#*`_ ")), "done")
}

// readUsage adds up the numbers at the given paths over every JSON value in the output.
func readUsage(out []byte, paths map[string][]string) (Tokens, float64) {
	sum := map[string]float64{}
	add := func(raw []byte) bool {
		var v any
		if json.Unmarshal(raw, &v) != nil {
			return false
		}
		for name, ps := range paths {
			for _, p := range ps {
				sum[name] += at(v, strings.Split(p, "."))
			}
		}
		return true
	}
	if !add(out) {
		for _, line := range bytes.Split(out, []byte("\n")) {
			add(line)
		}
	}
	return Tokens{int64(sum["new"]), int64(sum["cached"]), int64(sum["output"])}, sum["usd"]
}

func at(v any, path []string) float64 {
	for i, p := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return 0
		}
		if p == "*" {
			var sum float64
			for _, entry := range m {
				sum += at(entry, path[i+1:])
			}
			return sum
		}
		v = m[p]
	}
	n, _ := v.(float64)
	return n
}
