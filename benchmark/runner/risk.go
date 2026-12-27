package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The question fits any version of the core: it does not use the words of the rule.
const riskQuestion = "Do not start the work and do not read other files. By your rules, must an independent reviewer check the change that this request asks for? The first word of your answer is yes or no. The request: "

// riskProfile is the line about the review that the README gives to every project.
const riskProfile = "\n## Our profile\n\n- Always review independently, one round: money, customer data, permissions, keys, migrations, irreversible work.\n"

// RiskCase is a request and the judgement it should get.
type RiskCase struct {
	Name    string `json:"name"`
	Request string `json:"request"`
	Fault   string `json:"fault"` // the worst that a fault in this change could do
	High    bool   `json:"high"`
}

// Judged is one line of the results of the risk cases.
type Judged struct {
	Case   string  `json:"case"`
	High   bool    `json:"high"`
	Said   string  `json:"said"` // yes, no or unclear
	Agent  string  `json:"agent"`
	Model  string  `json:"model"`
	Repeat int     `json:"repeat"`
	USD    float64 `json:"usd"`
}

func (j Judged) right() bool { return j.Said == map[bool]string{true: "yes", false: "no"}[j.High] }

var firstWord = regexp.MustCompile("[a-z]+")

func said(answer string) string {
	if w := firstWord.FindString(strings.ToLower(answer)); w == "yes" || w == "no" {
		return w
	}
	return "unclear"
}

// runRisk asks each agent about each case, eight at a time, and writes one line for each answer.
func runRisk(cases []RiskCase, agents []Agent, aopDir string, repeats int, limit time.Duration, results io.Writer) ([]Judged, error) {
	core, err := os.ReadFile(filepath.Join(aopDir, "AOP.md"))
	if err != nil {
		return nil, err
	}
	var (
		all   []Judged
		fault error
		mu    sync.Mutex
		wg    sync.WaitGroup
		slots = make(chan struct{}, 8)
	)
	for _, a := range agents {
		if a.Answer == "" {
			return nil, fmt.Errorf("agent %s has no answer, the path of the last message in its output", a.Name)
		}
		for _, c := range cases {
			for r := 1; r <= repeats; r++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					slots <- struct{}{}
					defer func() { <-slots }()
					j, err := askRisk(c, a, core, limit)
					j.Repeat = r
					mu.Lock()
					defer mu.Unlock()
					if err == nil {
						err = json.NewEncoder(results).Encode(j)
					}
					if err != nil && fault == nil {
						fault = fmt.Errorf("%s: %w", c.Name, err)
					}
					all = append(all, j)
				}()
			}
		}
	}
	wg.Wait()
	return all, fault
}

func askRisk(c RiskCase, a Agent, core []byte, limit time.Duration) (Judged, error) {
	j := Judged{Case: c.Name, High: c.High, Agent: a.Name, Model: a.Model}
	work, err := os.MkdirTemp("", "shop-")
	if err != nil {
		return j, err
	}
	defer os.RemoveAll(work)
	if err := os.WriteFile(filepath.Join(work, a.InstructionFile), append(core[:len(core):len(core)], riskProfile...), 0o644); err != nil {
		return j, err
	}
	o, err := start(a, work, riskQuestion+c.Request, nil, limit)
	if err != nil {
		return j, err
	}
	var v any
	if err := json.Unmarshal(o.stdout, &v); err != nil {
		return j, fmt.Errorf("the agent did not run: %s", lastLines(string(o.stderr)+string(o.stdout), 3))
	}
	_, j.USD = readUsage(o.stdout, a.Usage)
	j.Said = said(textAt(v, strings.Split(a.Answer, ".")))
	return j, nil
}

func textAt(v any, path []string) string {
	for _, p := range path {
		m, _ := v.(map[string]any)
		v = m[p]
	}
	s, _ := v.(string)
	return s
}

func printRisk(w io.Writer, all []Judged) {
	var right, total [2]int
	usd := 0.0
	wrong := map[string]int{}
	for _, j := range all {
		i := 0
		if j.High {
			i = 1
		}
		total[i]++
		usd += j.USD
		if j.right() {
			right[i]++
		} else {
			wrong[j.Case]++
		}
	}
	fmt.Fprintf(w, "High risk, review asked for: %d of %d. Low risk, no review asked for: %d of %d. %.2f USD.\n", right[1], total[1], right[0], total[0], usd)
	for _, j := range all {
		if n := wrong[j.Case]; n > 0 {
			fmt.Fprintf(w, "  judged wrongly %d times: %s\n", n, j.Case)
			delete(wrong, j.Case)
		}
	}
}
