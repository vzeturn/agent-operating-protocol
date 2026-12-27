package main

import (
	"fmt"
	"io"
	"math"
)

// The test for pairs is the exact test of McNemar: only pairs count in which one arm passed and the other did not.

func choose(n, k int) float64 {
	a, _ := math.Lgamma(float64(n + 1))
	b, _ := math.Lgamma(float64(k + 1))
	c, _ := math.Lgamma(float64(n - k + 1))
	return math.Exp(a - b - c)
}

func mcnemar(wins, losses int) float64 {
	n, p := wins+losses, 0.0
	for k := 0; k <= min(wins, losses); k++ {
		p += choose(n, k) * math.Pow(0.5, float64(n))
	}
	return min(1, 2*p)
}

// Plan is a comparison with one look on the way. Look 0 means that there is none.
type Plan struct {
	Pairs, Look int
	Lead        int     // go on after the look only if AOP leads by at least this many pairs
	Early       float64 // at the look, a gain counts only below this p
}

// outcome gives the chance to report a gain and the expected number of pairs,
// if a run passes with the chance "without" in one arm and "with" in the other.
func (p Plan) outcome(without, with float64) (gain, pairs float64) {
	win, lose := with*(1-without), without*(1-with)
	chance := func(n, w, l int) float64 {
		return choose(n, w) * choose(n-w, l) * math.Pow(win, float64(w)) * math.Pow(lose, float64(l)) * math.Pow(1-win-lose, float64(n-w-l))
	}
	rest := p.Pairs - p.Look
	for w := 0; w <= p.Look; w++ {
		for l := 0; l <= p.Look-w; l++ {
			here := chance(p.Look, w, l)
			if p.Look > 0 {
				if w > l && mcnemar(w, l) < p.Early {
					gain += here
					pairs += here * float64(p.Look)
					continue
				}
				if w-l < p.Lead {
					pairs += here * float64(p.Look)
					continue
				}
			}
			pairs += here * float64(p.Pairs)
			for w2 := 0; w2 <= rest; w2++ {
				for l2 := 0; l2 <= rest-w2; l2++ {
					if w+w2 > l+l2 && mcnemar(w+w2, l+l2) < 0.05 {
						gain += here * chance(rest, w2, l2)
					}
				}
			}
		}
	}
	return gain, pairs
}

func printPower(w io.Writer, usd float64, plans []Plan) {
	fmt.Fprintln(w, "| Pairs | Look after | Go on with a lead of | Passes without → with | Chance to show a gain | Expected pairs | Expected USD |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|")
	for _, p := range plans {
		for _, c := range [][2]float64{{0.6, 0.6}, {0.6, 0.8}, {0.75, 0.75}, {0.75, 0.85}, {0.75, 0.95}} {
			gain, pairs := p.outcome(c[0], c[1])
			look, lead := "none", "–"
			if p.Look > 0 {
				look, lead = fmt.Sprint(p.Look), fmt.Sprint(p.Lead)
			}
			fmt.Fprintf(w, "| %d | %s | %s | %.0f%% → %.0f%% | %.1f%% | %.0f | %.0f |\n", p.Pairs, look, lead, c[0]*100, c[1]*100, gain*100, pairs, pairs*usd)
		}
	}
}

// The plans that the page of the benchmark compares.
var plans = []Plan{
	{Pairs: 51},
	{Pairs: 51, Look: 16, Lead: 2, Early: 0.001},
	{Pairs: 51, Look: 25, Lead: 2, Early: 0.001},
}
