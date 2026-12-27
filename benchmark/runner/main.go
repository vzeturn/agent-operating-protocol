// Command runner compares sets of rules for agents on the same small tasks.
//
//	runner selftest                         check the tasks themselves; no model, no cost
//	runner plan   -agents agents.json       say how many runs there are, and what they cost
//	runner run    -agents agents.json       run them; a second start goes on where it stopped
//	runner report -results results.jsonl    print the table
//	runner risk   -agents agents.json       ask which of the risk cases need an independent review
//	runner hard-check -hard DIR -only IDS    check hard tasks: nothing done fails, the reference passes; no cost
//	runner hard   -hard DIR -only IDS        run hard tasks without rules and with AOP, in pairs
//	runner power                            what a number of pairs can show, and what it costs
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if err := command(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func command(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("use: runner selftest | plan | run | report | risk | hard-check | hard | power")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	var (
		tasksDir   = fs.String("tasks", "../tasks", "directory of the tasks")
		aopDir     = fs.String("aop", "../../aop", "directory of the rules under test")
		agentsFile = fs.String("agents", "agents.json", "the agents to compare")
		results    = fs.String("results", "results.jsonl", "file of the results")
		keep       = fs.String("keep", "", "directory for the work and output of each run")
		armList    = fs.String("arms", strings.Join(arms, ","), "arms to run")
		casesFile  = fs.String("cases", "../risk-cases.json", "the cases for \"risk\"")
		only       = fs.String("only", "", "names of the tasks to run, separated by commas; empty means all")
		repeats    = fs.Int("repeats", 4, "runs of each task in each arm")
		seed       = fs.Int64("seed", 1, "seed of the random order")
		minutes    = fs.Int("minutes", 20, "time limit of one run; for \"hard\" 50 if not given")
		limit      = fs.Int("limit", 0, "stop after this many new runs; 0 means no limit")
		hardDir    = fs.String("hard", "", "directory of the tasks of SWE-bench Pro V2")
		toolDir    = fs.String("tool", "", "directory with the program \"claude\" for linux, for \"hard\"")
		model      = fs.String("model", "claude-sonnet-5-6", "model for \"hard\"")
		runUSD     = fs.Float64("run-usd", 2, "money limit of one run of \"hard\"")
		maxLimit   = fs.Float64("max-limit", 0.8, "\"hard\" starts no pair once this share of a limit of the account is used")
		pairUSD    = fs.Float64("pair-usd", 1.8, "price of a pair, for \"power\"")
		maxUSD     = fs.Float64("max-usd", 0, "start no run once the results file has cost this much; 0 means no limit")
	)
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if args[0] == "report" {
		rs, err := readResults(*results)
		if err != nil {
			return err
		}
		if len(rs) == 0 {
			return fmt.Errorf("%s holds no results", *results)
		}
		printReport(os.Stdout, rs)
		return nil
	}
	switch args[0] {
	case "proxy":
		return proxy(":8080", modelHost)
	case "power":
		printPower(os.Stdout, *pairUSD, plans)
		return nil
	case "hard", "hard-check":
		ids := strings.Split(*only, ",")
		if *hardDir == "" || *only == "" {
			return fmt.Errorf("%s needs -hard and -only", args[0])
		}
		h := Hard{Dir: *hardDir, AOP: *aopDir, Tool: *toolDir, Keep: *keep, Results: *results, Model: *model,
			RunUSD: *runUSD, MaxUSD: *maxUSD, MaxLimit: *maxLimit, Minutes: 50}
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "minutes" {
				h.Minutes = *minutes
			}
		})
		if args[0] == "hard" {
			if h.Tool == "" || h.Keep == "" || h.MaxUSD == 0 {
				return fmt.Errorf("hard needs -tool, -keep and -max-usd")
			}
			return h.pairs(ids)
		}
		for _, id := range ids {
			if err := h.check(id); err != nil {
				return err
			}
		}
		return nil
	}
	tasks, err := loadTasks(*tasksDir)
	if err != nil {
		return err
	}
	if *only != "" {
		if tasks, err = pick(tasks, strings.Split(*only, ",")); err != nil {
			return err
		}
	}
	if args[0] == "selftest" {
		return selftest(tasks)
	}
	raw, err := os.ReadFile(*agentsFile)
	if err != nil {
		return err
	}
	var agents []Agent
	if err := json.Unmarshal(raw, &agents); err != nil {
		return fmt.Errorf("%s: %w", *agentsFile, err)
	}
	for _, a := range agents {
		if a.Name == "" || a.Model == "" || a.InstructionFile == "" || len(a.Command) == 0 {
			return fmt.Errorf("%s: each agent needs name, model, command and instruction_file", *agentsFile)
		}
	}
	if args[0] == "risk" {
		raw, err := os.ReadFile(*casesFile)
		if err != nil {
			return err
		}
		var cases []RiskCase
		if err := json.Unmarshal(raw, &cases); err != nil {
			return fmt.Errorf("%s: %w", *casesFile, err)
		}
		out, err := os.OpenFile(*results, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer out.Close()
		all, err := runRisk(cases, agents, *aopDir, *repeats, time.Duration(*minutes)*time.Minute, out)
		printRisk(os.Stdout, all)
		return err
	}
	js := jobs(tasks, agents, strings.Split(*armList, ","), *repeats, *seed)
	done, err := readResults(*results)
	if err != nil {
		return err
	}
	switch args[0] {
	case "plan":
		fmt.Printf("%d tasks, %d agents, arms %s, %d repeats: %d runs\n", len(tasks), len(agents), *armList, *repeats, len(js))
		var usd, seconds float64
		n := 0
		for _, r := range done {
			if r.Invalid == "" {
				usd, seconds, n = usd+r.USD, seconds+r.Seconds, n+1
			}
		}
		if n == 0 {
			fmt.Printf("no cost estimate: %s holds no runs yet; make a small trial first\n", *results)
			return nil
		}
		f := float64(len(js)) / float64(n)
		fmt.Printf("from %d runs in %s: about %.2f USD and %.0f minutes one after the other\n", n, *results, usd*f, seconds*f/60)
		return nil
	case "run":
		have := map[string]bool{}
		started, spent := 0, 0.0
		for _, r := range done {
			spent += r.USD
			if r.Invalid == "" {
				have[r.key()] = true
			}
		}
		out, err := os.OpenFile(*results, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer out.Close()
		for i, j := range js {
			probe := Result{Task: j.task.Name, Arm: j.arm, Agent: j.agent.Name, Model: j.agent.Model, Repeat: j.repeat}
			if have[probe.key()] {
				continue
			}
			if *limit > 0 && started >= *limit {
				return nil
			}
			if *maxUSD > 0 && spent >= *maxUSD {
				return fmt.Errorf("stopped at %.2f USD, the limit is %.2f", spent, *maxUSD)
			}
			started++
			r, err := runJob(j, i+1, *aopDir, *keep, time.Duration(*minutes)*time.Minute)
			if err != nil {
				return err
			}
			spent += r.USD
			if err := json.NewEncoder(out).Encode(r); err != nil {
				return err
			}
			fmt.Printf("%d/%d %s %s %s: accepted %v, %.0f s %s\n", i+1, len(js), r.Agent, r.Task, r.Arm, r.Accepted, r.Seconds, r.Invalid)
			if r.Invalid != "" {
				return fmt.Errorf("the agent did not run; repair this and start again")
			}
		}
		return nil
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func pick(tasks []Task, names []string) ([]Task, error) {
	var out []Task
	for _, n := range names {
		found := false
		for _, t := range tasks {
			if t.Name == n {
				out, found = append(out, t), true
			}
		}
		if !found {
			return nil, fmt.Errorf("no task named %q", n)
		}
	}
	return out, nil
}

// selftest proves the hidden checks: the good solution passes all of them, the careless one lets every named fault through.
func selftest(tasks []Task) error {
	bad := 0
	for _, t := range tasks {
		for _, kind := range []string{"solution", "naive"} {
			problems, err := selftestOne(t, kind)
			if err != nil {
				return err
			}
			for _, p := range problems {
				bad++
				fmt.Println("FAIL", p)
			}
		}
		fmt.Println("checked", t.Name)
	}
	if bad > 0 {
		return fmt.Errorf("%d problems", bad)
	}
	return nil
}

func selftestOne(t Task, kind string) ([]string, error) {
	work, err := os.MkdirTemp("", "aop-self-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	for _, d := range []string{"repo", kind} {
		if err := overlay(t.Dir+"/"+d, work); err != nil {
			return nil, err
		}
	}
	outcomes, err := judge(t, work)
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, o := range outcomes {
		want := kind == "solution" || o.Check.Fault == ""
		if o.Pass != want {
			problems = append(problems, fmt.Sprintf("%s, %s: %q passed=%v, expected %v\n%s", t.Name, kind, o.Check.Name, o.Pass, want, o.Detail))
		}
	}
	return problems, nil
}
