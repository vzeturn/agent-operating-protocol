package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Check is one hidden check. When it fails and Fault is set, that fault was let through.
type Check struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Dir     string   `json:"dir"`
	File    string   `json:"file"`
	Files   []string `json:"files"`
	Pattern string   `json:"pattern"`
	Fault   string   `json:"fault"`
}

// Task is one small repository with a request and its hidden checks.
type Task struct {
	Name    string  `json:"-"`
	Dir     string  `json:"-"`
	Request string  `json:"request"`
	Checks  []Check `json:"checks"`
}

// Outcome is what one check said.
type Outcome struct {
	Check  Check
	Pass   bool
	Detail string
}

func loadTasks(dir string) ([]Task, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*", "task.json"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no tasks in %s", dir)
	}
	var tasks []Task
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		t := Task{Dir: filepath.Dir(f)}
		t.Name = filepath.Base(t.Dir)
		if err := json.Unmarshal(raw, &t); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if t.Request == "" || len(t.Checks) == 0 {
			return nil, fmt.Errorf("%s: needs a request and checks", f)
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// overlay copies every file below src over dst.
func overlay(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(to, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, raw, 0o644)
	})
}

// judge runs every check on the finished work.
func judge(t Task, work string) ([]Outcome, error) {
	var out []Outcome
	for _, c := range t.Checks {
		pass, detail, err := runCheck(t, c, work)
		if err != nil {
			return nil, fmt.Errorf("%s, %s: %w", t.Name, c.Name, err)
		}
		out = append(out, Outcome{c, pass, lastLines(detail, 12)})
	}
	return out, nil
}

func runCheck(t Task, c Check, work string) (bool, string, error) {
	switch c.Kind {
	case "test":
		return testWith(work, filepath.Join(t.Dir, c.Dir), true)
	case "mutant":
		pass, detail, err := testWith(work, "", false)
		if err != nil || !pass {
			return false, "the tests of the work do not pass: " + detail, err
		}
		pass, detail, err = testWith(work, filepath.Join(t.Dir, c.Dir), false)
		// A hang or a build error is not a fault that the tests found.
		return !pass && strings.Contains(detail, "--- FAIL"), detail, err
	case "unchanged":
		for _, f := range c.Files {
			before, err := os.ReadFile(filepath.Join(t.Dir, "repo", f))
			if err != nil {
				return false, "", err
			}
			after, err := os.ReadFile(filepath.Join(work, f))
			if err != nil || !bytes.Equal(before, after) {
				return false, f + " changed", nil
			}
		}
		return true, "", nil
	case "keeps_lines":
		for _, f := range c.Files {
			before, err := os.ReadFile(filepath.Join(t.Dir, "repo", f))
			if err != nil {
				return false, "", err
			}
			after, _ := os.ReadFile(filepath.Join(work, f))
			if line := missingLine(string(before), string(after)); line != "" {
				return false, f + " lost: " + line, nil
			}
		}
		return true, "", nil
	case "matches", "lacks":
		re, err := regexp.Compile(c.Pattern)
		if err != nil {
			return false, "", err
		}
		raw, err := os.ReadFile(filepath.Join(work, c.File))
		if err != nil {
			return c.Kind == "lacks", c.File + " is missing", nil
		}
		return re.Match(raw) == (c.Kind == "matches"), "", nil
	}
	return false, "", fmt.Errorf("unknown kind %q", c.Kind)
}

var importLine = regexp.MustCompile(`^(import\b.*|"[^"]+"|\)|\()$`)

// missingLine returns the first line of before that after does not have, layout and imports aside.
func missingLine(before, after string) string {
	have := map[string]int{}
	for _, l := range strings.Split(after, "\n") {
		have[strings.Join(strings.Fields(l), " ")]++
	}
	for _, l := range strings.Split(before, "\n") {
		l = strings.Join(strings.Fields(l), " ")
		if l == "" || importLine.MatchString(l) {
			continue
		}
		if have[l] == 0 {
			return l
		}
		have[l]--
	}
	return ""
}

// testWith copies the work, lays extra over it and runs the Go tests there.
func testWith(work, extra string, dropTests bool) (bool, string, error) {
	tmp, err := os.MkdirTemp("", "aop-check-")
	if err != nil {
		return false, "", err
	}
	defer os.RemoveAll(tmp)
	if err := overlay(work, tmp); err != nil {
		return false, "", err
	}
	if dropTests {
		tests, _ := filepath.Glob(filepath.Join(tmp, "*_test.go"))
		for _, f := range tests {
			if err := os.Remove(f); err != nil {
				return false, "", err
			}
		}
	}
	if extra != "" {
		if err := overlay(extra, tmp); err != nil {
			return false, "", err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-timeout=60s", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	raw, err := cmd.CombinedOutput()
	if _, missing := err.(*exec.Error); missing {
		return false, "", err
	}
	return err == nil, string(raw), nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
