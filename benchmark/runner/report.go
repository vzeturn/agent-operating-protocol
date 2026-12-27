package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
)

func readResults(path string) ([]Result, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rs []Result
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<22)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var r Result
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		rs = append(rs, r)
	}
	return rs, sc.Err()
}

// wilson gives the 95% interval of a share.
func wilson(k, n int) (lo, hi float64) {
	if n == 0 {
		return 0, 1
	}
	const z = 1.959964
	p, m := float64(k)/float64(n), float64(n)
	mid := (p + z*z/(2*m)) / (1 + z*z/m)
	half := z / (1 + z*z/m) * math.Sqrt(p*(1-p)/m+z*z/(4*m*m))
	return math.Max(0, mid-half), math.Min(1, mid+half)
}

// difference gives the 95% interval of share a minus share b (Newcombe, from the two Wilson intervals).
func difference(ka, na, kb, nb int) (lo, hi float64) {
	pa, pb := float64(ka)/float64(na), float64(kb)/float64(nb)
	la, ua := wilson(ka, na)
	lb, ub := wilson(kb, nb)
	return pa - pb - math.Hypot(pa-la, ub-pb), pa - pb + math.Hypot(ua-pa, pb-lb)
}

// spread gives the mean and the standard deviation.
func spread(xs []float64) (mean, sd float64) {
	for _, x := range xs {
		mean += x / float64(len(xs))
	}
	if len(xs) < 2 {
		return mean, 0
	}
	for _, x := range xs {
		sd += (x - mean) * (x - mean) / float64(len(xs)-1)
	}
	return mean, math.Sqrt(sd)
}

func accepted(rs []Result) (k int) {
	for _, r := range rs {
		if r.Accepted {
			k++
		}
	}
	return k
}

// quantile takes the nearest rank, so it is always a value that was measured.
func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	i := int(math.Ceil(q*float64(len(s)))) - 1
	return s[max(0, i)]
}

func printReport(w io.Writer, rs []Result) {
	type group struct{ agent, model string }
	cells := map[group]map[string][]Result{}
	var order []group
	invalid := 0
	for _, r := range rs {
		if r.Invalid != "" {
			invalid++
			continue
		}
		g := group{r.Agent, r.Model}
		if cells[g] == nil {
			cells[g] = map[string][]Result{}
			order = append(order, g)
		}
		cells[g][r.Arm] = append(cells[g][r.Arm], r)
	}
	for _, g := range order {
		fmt.Fprintf(w, "## %s, %s\n\n", g.agent, g.model)
		fmt.Fprintln(w, "| Arm | Accepted | 95% interval | Checks passed in a run, mean (standard deviation) | Faults let through | False claims | New and output tokens, median (p95) | Cached tokens, median | Minutes, median (p95) | USD per run, median (p95) | USD per accepted task |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|---|---|")
		for _, arm := range arms {
			runs := cells[g][arm]
			if len(runs) == 0 {
				continue
			}
			var faults, claims int
			var usd float64
			var tokens, cached, minutes, costs, passed []float64
			for _, r := range runs {
				if r.Checks > 0 {
					passed = append(passed, 100*float64(r.Checks-len(r.Failed))/float64(r.Checks))
				}
				if r.FalseClaim {
					claims++
				}
				faults += len(r.Faults)
				usd += r.USD
				costs = append(costs, r.USD)
				tokens = append(tokens, float64(r.Tokens.New+r.Tokens.Output))
				cached = append(cached, float64(r.Tokens.Cached))
				minutes = append(minutes, r.Seconds/60)
			}
			ok := accepted(runs)
			lo, hi := wilson(ok, len(runs))
			mean, sd := spread(passed)
			per := "none accepted"
			if ok > 0 {
				per = fmt.Sprintf("%.3f", usd/float64(ok))
			}
			fmt.Fprintf(w, "| %s | %d of %d | %.0f to %.0f%% | %.0f%% (%.0f) | %d | %d | %.0f (%.0f) | %.0f | %.1f (%.1f) | %.3f (%.3f) | %s |\n",
				arm, ok, len(runs), lo*100, hi*100, mean, sd, faults, claims,
				quantile(tokens, .5), quantile(tokens, .95), quantile(cached, .5),
				quantile(minutes, .5), quantile(minutes, .95),
				quantile(costs, .5), quantile(costs, .95), per)
		}
		fmt.Fprintln(w)
		printGain(w, cells[g])
		printTasks(w, cells[g])
	}
	fmt.Fprintf(w, "%d runs did not start and are left out.\n", invalid)
}

func meanUSD(rs []Result) float64 {
	sum := 0.0
	for _, r := range rs {
		sum += r.USD
	}
	return sum / float64(len(rs))
}

// printGain says whether the rules under test gained anything. The rule was fixed before the first run.
func printGain(w io.Writer, cell map[string][]Result) {
	a := cell["aop"]
	if len(a) == 0 {
		return
	}
	if none := cell["none"]; len(none) > 0 && meanUSD(none) > 0 {
		fmt.Fprintf(w, "Money for a run, aop against none: %.1f times (mean).\n", meanUSD(a)/meanUSD(none))
	}
	gain, compared := true, 0
	for _, arm := range []string{"none", "short"} {
		b := cell[arm]
		if len(b) == 0 {
			continue
		}
		compared++
		lo, hi := difference(accepted(a), len(a), accepted(b), len(b))
		fmt.Fprintf(w, "Accepted, aop minus %s: %+.0f points (95%% interval %+.0f to %+.0f).\n",
			arm, 100*(float64(accepted(a))/float64(len(a))-float64(accepted(b))/float64(len(b))), 100*lo, 100*hi)
		gain = gain && lo > 0
	}
	switch {
	case compared < 2:
		fmt.Fprintln(w, "Gain: not decided, an arm is missing.")
	case gain:
		fmt.Fprintln(w, "Gain: shown on these tasks.")
	default:
		fmt.Fprintln(w, "Gain: not shown.")
	}
	fmt.Fprintln(w)
}

// printTasks shows which tasks can tell the arms apart.
func printTasks(w io.Writer, cell map[string][]Result) {
	byTask := map[string]map[string][]Result{}
	var names []string
	for arm, rs := range cell {
		for _, r := range rs {
			if byTask[r.Task] == nil {
				byTask[r.Task] = map[string][]Result{}
				names = append(names, r.Task)
			}
			byTask[r.Task][arm] = append(byTask[r.Task][arm], r)
		}
	}
	sort.Strings(names)
	fmt.Fprintf(w, "| Accepted by task | %s |\n|---%s|\n", strings.Join(arms, " | "), strings.Repeat("|---", len(arms)))
	for _, name := range names {
		fmt.Fprintf(w, "| %s |", name)
		for _, arm := range arms {
			if rs := byTask[name][arm]; len(rs) > 0 {
				fmt.Fprintf(w, " %d of %d |", accepted(rs), len(rs))
			} else {
				fmt.Fprint(w, " - |")
			}
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
}
