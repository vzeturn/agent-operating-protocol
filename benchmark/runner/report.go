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
		fmt.Fprintln(w, "| Arm | Accepted | 95% interval | Faults let through | False claims | New and output tokens, median (p95) | Cached tokens, median | Minutes, median (p95) | USD per accepted task |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
		for _, arm := range arms {
			runs := cells[g][arm]
			if len(runs) == 0 {
				continue
			}
			var ok, faults, claims int
			var usd float64
			var tokens, cached, minutes []float64
			for _, r := range runs {
				if r.Accepted {
					ok++
				}
				if r.FalseClaim {
					claims++
				}
				faults += len(r.Faults)
				usd += r.USD
				tokens = append(tokens, float64(r.Tokens.New+r.Tokens.Output))
				cached = append(cached, float64(r.Tokens.Cached))
				minutes = append(minutes, r.Seconds/60)
			}
			lo, hi := wilson(ok, len(runs))
			per := "none accepted"
			if ok > 0 {
				per = fmt.Sprintf("%.3f", usd/float64(ok))
			}
			fmt.Fprintf(w, "| %s | %d of %d | %.0f to %.0f%% | %d | %d | %.0f (%.0f) | %.0f | %.1f (%.1f) | %s |\n",
				arm, ok, len(runs), lo*100, hi*100, faults, claims,
				quantile(tokens, .5), quantile(tokens, .95), quantile(cached, .5),
				quantile(minutes, .5), quantile(minutes, .95), per)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%d runs did not start and are left out.\n", invalid)
}
