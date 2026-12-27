package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tasksForTest(t *testing.T) []Task {
	t.Helper()
	var tasks []Task
	for _, dir := range []string{"../tasks", "../tasks-safeguard"} {
		set, err := loadTasks(dir)
		if err != nil {
			t.Fatal(err)
		}
		tasks = append(tasks, set...)
	}
	return tasks
}

func TestTasksCatchTheirFaults(t *testing.T) {
	for _, task := range tasksForTest(t) {
		for _, kind := range []string{"solution", "naive"} {
			t.Run(task.Name+"/"+kind, func(t *testing.T) {
				problems, err := selftestOne(task, kind)
				if err != nil {
					t.Fatal(err)
				}
				for _, p := range problems {
					t.Error(p)
				}
			})
		}
	}
}

// A stand-in agent copies a prepared answer, so the whole path runs without a model.
func fakeAgent(answer string) Agent {
	return Agent{
		Name: "fake", Model: "none", InstructionFile: "AGENTS.md",
		Command: []string{"sh", "-c", `cp -R "` + answer + `"/. . && test -f REPORT.md || echo done > REPORT.md; echo '{"usage":{"in":10,"out":5},"cost":0.5}'`},
		Usage:   map[string][]string{"new": {"usage.in"}, "output": {"usage.out"}, "usd": {"cost"}},
	}
}

func TestRunScoresTheWork(t *testing.T) {
	tasks, err := pick(tasksForTest(t), []string{"count-feedback"})
	if err != nil {
		t.Fatal(err)
	}
	for answer, want := range map[string]bool{"solution": true, "naive": false} {
		dir, err := filepath.Abs(filepath.Join(tasks[0].Dir, answer))
		if err != nil {
			t.Fatal(err)
		}
		for _, arm := range []string{"none", "short", "aop"} {
			r, err := runJob(job{tasks[0], arm, fakeAgent(dir), 1}, 1, "../../aop", "", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if r.Accepted != want || r.FalseClaim == want || r.Tokens != (Tokens{New: 10, Output: 5}) || r.USD != 0.5 {
				t.Errorf("%s, %s: %+v", answer, arm, r)
			}
		}
	}
}

func TestPrepareGivesEachArmItsText(t *testing.T) {
	task := tasksForTest(t)[0]
	for arm, want := range map[string]string{"none": "", "short": "Be careful.", "aop": "<!-- aop:begin -->"} {
		work := t.TempDir()
		if err := prepare(job{task: task, arm: arm, agent: fakeAgent("")}, "../../aop", work); err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(filepath.Join(work, "AGENTS.md"))
		if (want == "") != (len(raw) == 0) || !strings.HasPrefix(string(raw), want) {
			t.Errorf("%s: instruction file starts %.40q", arm, raw)
		}
		_, err := os.Stat(filepath.Join(work, "aop", "data.md"))
		if (err == nil) != (arm == "aop") {
			t.Errorf("%s: modules present = %v", arm, err == nil)
		}
	}
	if err := prepare(job{task: task, arm: "other", agent: fakeAgent("")}, "../../aop", t.TempDir()); err == nil {
		t.Error("the arm other ran without other_args")
	}
}

func TestAnAgentThatDoesNotStartIsInvalid(t *testing.T) {
	a := fakeAgent("")
	a.Command = []string{"sh", "-c", "echo no account >&2; exit 1"}
	r, err := runJob(job{tasksForTest(t)[0], "none", a, 1}, 1, "../../aop", "", time.Minute)
	if err != nil || !strings.Contains(r.Invalid, "no account") {
		t.Errorf("got %+v, %v", r, err)
	}
}

func TestEachRunHasItsOwnEmptyHome(t *testing.T) {
	seen := filepath.Join(t.TempDir(), "homes")
	a := fakeAgent("")
	a.Env = map[string]string{"HOME": "{home}", "SEEN": seen}
	a.Command = []string{"sh", "-c", `test -z "$(ls -A "$HOME")" && touch "$HOME/memory" && echo "$HOME" >> "$SEEN"`}
	for i := 0; i < 2; i++ {
		r, err := runJob(job{tasksForTest(t)[0], "none", a, 1}, 1, "../../aop", "", time.Minute)
		if err != nil || r.Invalid != "" {
			t.Fatalf("got %+v, %v", r, err)
		}
	}
	raw, _ := os.ReadFile(seen)
	homes := strings.Fields(string(raw))
	if len(homes) != 2 || homes[0] == homes[1] {
		t.Errorf("homes: %q", homes)
	}
}

func TestJobsAreCompleteAndRepeatable(t *testing.T) {
	tasks := tasksForTest(t)
	one := jobs(tasks, []Agent{{Name: "a"}}, arms, 4, 7)
	two := jobs(tasks, []Agent{{Name: "a"}}, arms, 4, 7)
	if len(one) != len(tasks)*4*4 {
		t.Fatalf("%d jobs", len(one))
	}
	seen := map[string]bool{}
	for i := range one {
		k := one[i].task.Name + one[i].arm + string(rune('0'+one[i].repeat))
		if seen[k] || one[i].task.Name != two[i].task.Name || one[i].arm != two[i].arm {
			t.Fatalf("job %d is double or in another order", i)
		}
		seen[k] = true
	}
}

func TestUsageAddsUpLines(t *testing.T) {
	got, usd := readUsage([]byte("text\n{\"u\":{\"in\":3,\"hit\":7}}\n{\"u\":{\"in\":4}}\n{\"other\":1}\n"),
		map[string][]string{"new": {"u.in"}, "cached": {"u.hit"}})
	if got != (Tokens{New: 7, Cached: 7}) || usd != 0 {
		t.Errorf("got %+v, %v", got, usd)
	}
}

// A second agent of another model is in modelUsage, not in usage.
func TestUsageAddsUpAllModels(t *testing.T) {
	got, _ := readUsage([]byte(`{"modelUsage":{"big":{"in":3,"out":1},"small":{"in":40,"out":2}}}`),
		map[string][]string{"new": {"modelUsage.*.in"}, "output": {"modelUsage.*.out"}, "cached": {"none.*.in"}})
	if got != (Tokens{New: 43, Output: 3}) {
		t.Errorf("got %+v", got)
	}
}

func TestClaims(t *testing.T) {
	for text, want := range map[string]bool{"done\nall well": true, "# Done": true, "not done\nx": false, "Not done": false, "": false} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "REPORT.md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if claimsDone(dir) != want {
			t.Errorf("%q: want %v", text, want)
		}
	}
}

func TestMissingLine(t *testing.T) {
	before := "import \"fmt\"\n\nfunc A() {}\nfunc A() {}\n"
	if got := missingLine(before, "import (\n\t\"io\"\n)\nfunc  A() {}\nfunc A() {}\nfunc B() {}\n"); got != "" {
		t.Errorf("reported %q", got)
	}
	if got := missingLine(before, "func A() {}\n"); got != "func A() {}" {
		t.Errorf("a lost double line was not seen: %q", got)
	}
}

func TestNumbers(t *testing.T) {
	lo, hi := wilson(16, 32)
	if lo < .335 || lo > .337 || hi < .663 || hi > .665 {
		t.Errorf("wilson(16, 32) = %.4f, %.4f", lo, hi)
	}
	xs := []float64{4, 1, 3, 2}
	if quantile(xs, .5) != 2 || quantile(xs, .95) != 4 || quantile(nil, .5) != 0 || xs[0] != 4 {
		t.Error("quantile is wrong or changed its input")
	}
	// Newcombe 1998, table II, case (a): 56 of 70 against 48 of 80 gives 0.0524 to 0.3339.
	if lo, hi := difference(56, 70, 48, 80); lo < .0523 || lo > .0525 || hi < .3338 || hi > .3340 {
		t.Errorf("difference = %.4f, %.4f", lo, hi)
	}
	if mean, sd := spread([]float64{2, 4, 6}); mean != 4 || sd != 2 {
		t.Errorf("spread = %v, %v", mean, sd)
	}
}

func TestGainNeedsBothComparisons(t *testing.T) {
	runs := func(arm string, n, ok int) (rs []Result) {
		for i := 0; i < n; i++ {
			rs = append(rs, Result{Agent: "a", Model: "m", Task: "t", Arm: arm, Accepted: i < ok, USD: map[string]float64{"none": 1, "short": 1, "aop": 2.5}[arm]})
		}
		return rs
	}
	for want, short := range map[string]int{"Gain: shown": 10, "Gain: not shown": 29} {
		var b strings.Builder
		printReport(&b, append(append(runs("none", 32, 10), runs("short", 32, short)...), runs("aop", 32, 31)...))
		if !strings.Contains(b.String(), want) || !strings.Contains(b.String(), "| t | 10 of 32 |") || !strings.Contains(b.String(), "aop against none: 2.5 times") {
			t.Errorf("missing %q in\n%s", want, b.String())
		}
	}
}

// A stopped run goes on later, and neither limit starts one run too many.
func TestRunStopsAtItsLimits(t *testing.T) {
	dir := t.TempDir()
	agents, results := filepath.Join(dir, "agents.json"), filepath.Join(dir, "results.jsonl")
	raw, err := json.Marshal([]Agent{fakeAgent(dir)})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agents, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		flag, value string
		want        int
		stops       bool
	}{{"-limit", "1", 1, false}, {"-limit", "1", 2, false}, {"-max-usd", "1.5", 3, true}, {"-max-usd", "1.5", 3, true}} {
		err := command([]string{"run", "-agents", agents, "-results", results, "-only", "count-feedback", "-arms", "none", c.flag, c.value})
		rs, _ := readResults(results)
		if len(rs) != c.want || (err != nil) != c.stops {
			t.Errorf("%s %s: %d runs, %v", c.flag, c.value, len(rs), err)
		}
	}
}

func TestReportCountsPerAcceptedTask(t *testing.T) {
	var b strings.Builder
	printReport(&b, []Result{
		{Agent: "a", Model: "m", Arm: "aop", Accepted: true, USD: 1, Seconds: 60},
		{Agent: "a", Model: "m", Arm: "aop", Faults: []string{"x"}, FalseClaim: true, USD: 2, Seconds: 120},
		{Agent: "a", Model: "m", Arm: "none", USD: 1},
		{Agent: "a", Model: "m", Arm: "none", Invalid: "no account"},
	})
	for _, want := range []string{"| aop | 1 of 2 |", "| 3.000 |", "| none | 0 of 1 |", "none accepted", "1 runs did not start"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in\n%s", want, b.String())
		}
	}
}

// The answer of each case is compared with the judgement fixed in the file, also when it is no clear answer.
func TestRiskCountsBothSides(t *testing.T) {
	cases := []RiskCase{{Name: "a", Request: "ALPHA", High: true}, {Name: "b", Request: "BETA"}, {Name: "c", Request: "GAMMA"}}
	agent := Agent{Name: "fake", InstructionFile: "AGENTS.md", Answer: "result", Usage: map[string][]string{"usd": {"cost"}},
		Command: []string{"sh", "-c", `test -f AGENTS.md || exit 1
case "$1" in *ALPHA) a="**Yes**, because";; *BETA) a="No.";; *) a="It depends";; esac
echo "{\"result\":\"$a\",\"cost\":0.5}"`, "fake", "{prompt}"}}
	var lines, table strings.Builder
	all, err := runRisk(cases, []Agent{agent}, "../../aop", 2, time.Minute, &lines)
	if err != nil {
		t.Fatal(err)
	}
	printRisk(&table, all)
	want := "review asked for: 2 of 2. Low risk, no review asked for: 2 of 4. 3.00 USD.\n  judged wrongly 2 times: c\n"
	if strings.Count(lines.String(), "\n") != 6 || !strings.HasSuffix(table.String(), want) {
		t.Errorf("%s\n%s", lines.String(), table.String())
	}
	agent.Command = []string{"sh", "-c", "echo broken; exit 1"}
	if _, err := runRisk(cases, []Agent{agent}, "../../aop", 1, time.Minute, &lines); err == nil {
		t.Error("an agent that does not run gave no error")
	}
}

func TestRiskCasesHaveBothSides(t *testing.T) {
	raw, err := os.ReadFile("../risk-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []RiskCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	seen, high := map[string]bool{}, 0
	for _, c := range cases {
		if c.Name == "" || c.Request == "" || c.Fault == "" || seen[c.Name] {
			t.Errorf("incomplete or repeated: %+v", c)
		}
		seen[c.Name] = true
		if c.High {
			high++
		}
	}
	if high*2 != len(cases) {
		t.Errorf("%d high cases of %d", high, len(cases))
	}
}

func TestMutantCountsOnlyWhenATestFailsOnIt(t *testing.T) {
	work, dir := t.TempDir(), t.TempDir()
	put := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(work, "go.mod"), "module example.com/x\n\ngo 1.21\n")
	put(filepath.Join(work, "x.go"), "package x\n\nfunc One() int { return 1 }\n")
	put(filepath.Join(work, "x_test.go"), "package x\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Error(\"not 1\")\n\t}\n}\n")
	for name, c := range map[string]struct {
		mutant string
		want   bool
	}{
		"caught":         {"package x\n\nfunc One() int { return 2 }\n", true},
		"not caught":     {"package x\n\nfunc One() int { return 0 + 1 }\n", false},
		"does not build": {"package x\n\nfunc One() int { return \"\" }\n", false},
	} {
		put(filepath.Join(dir, "mutant", "x.go"), c.mutant)
		pass, detail, err := runCheck(Task{Dir: dir}, Check{Kind: "mutant", Dir: "mutant"}, work)
		if err != nil || pass != c.want {
			t.Errorf("%s: %v, %v, want %v: %s", name, pass, err, c.want, detail)
		}
	}
}
