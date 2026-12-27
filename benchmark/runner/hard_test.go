package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestPowerOfPairs(t *testing.T) {
	for _, c := range []struct {
		wins, losses int
		p            float64
	}{{6, 0, 0.03125}, {5, 0, 0.0625}, {0, 0, 1}, {3, 3, 1}} {
		if got := mcnemar(c.wins, c.losses); math.Abs(got-c.p) > 1e-9 {
			t.Errorf("mcnemar(%d, %d) = %v, want %v", c.wins, c.losses, got, c.p)
		}
	}
	for _, p := range plans {
		if gain, _ := p.outcome(0.75, 0.75); gain > 0.05 {
			t.Errorf("%+v reports a gain that is not there in %.3f of the cases", p, gain)
		}
	}
	if gain, pairs := (Plan{Pairs: 6}).outcome(0, 1); math.Abs(gain-1) > 1e-9 || math.Abs(pairs-6) > 1e-9 {
		t.Errorf("six wins of six: gain %v, pairs %v", gain, pairs)
	}
	if _, pairs := (Plan{Pairs: 51, Look: 20, Lead: 1, Early: 0.001}).outcome(1, 0); math.Abs(pairs-20) > 1e-9 {
		t.Errorf("a loss in each pair must stop at the look, took %v pairs", pairs)
	}
}

func TestProxyLetsOnlyTheModelThrough(t *testing.T) {
	model := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer model.Close()
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer other.Close()
	way := httptest.NewServer(proxyHandler(model.Listener.Addr().String()))
	defer way.Close()
	proxyURL, _ := url.Parse(way.URL)
	for _, c := range []struct {
		server *httptest.Server
		open   bool
	}{{model, true}, {other, false}} {
		client := c.server.Client()
		client.Transport.(*http.Transport).Proxy = func(*http.Request) (*url.URL, error) { return proxyURL, nil }
		res, err := client.Get(c.server.URL)
		if err == nil {
			res.Body.Close()
		}
		if (err == nil) != c.open {
			t.Errorf("open = %v, want %v (%v)", err == nil, c.open, err)
		}
	}
	if res, err := http.Get(way.URL + "/"); err != nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("a plain request must be refused: %v %v", res, err)
	}
}

func TestReadHardOutput(t *testing.T) {
	stream := "{\"type\":\"system\"}\n{\"type\":\"rate_limit_event\",\"rate_limit_info\":{\"utilization\":0.42}}\n"
	for _, c := range []struct{ line, end, invalid string }{
		{`{"type":"result","subtype":"success","total_cost_usd":0.5,"modelUsage":{"m":{"inputTokens":3,"cacheCreationInputTokens":4,"cacheReadInputTokens":5,"outputTokens":6}}}`, "success", ""},
		{`{"type":"result","subtype":"error_max_budget_usd","is_error":true,"total_cost_usd":0.5,"modelUsage":{"m":{"inputTokens":7,"cacheReadInputTokens":5,"outputTokens":6}}}`, "error_max_budget_usd", ""},
		{`{"type":"result","subtype":"success","is_error":true,"result":"limit reached","total_cost_usd":0.5,"modelUsage":{"m":{"inputTokens":7,"cacheReadInputTokens":5,"outputTokens":6}}}`, "success", "success: limit reached"},
		{`{"type":"result","subtype":"error_during_execution","is_error":true,"total_cost_usd":0.5,"modelUsage":{"m":{"inputTokens":7,"cacheReadInputTokens":5,"outputTokens":6}}}`, "error_during_execution", "error_during_execution: "},
	} {
		var r HardResult
		readHardOutput([]byte(stream+c.line+"\n"), &r)
		if r.End != c.end || r.Invalid != c.invalid || r.USD != 0.5 || r.LimitUsed != 0.42 || r.Tokens != (Tokens{7, 5, 6}) {
			t.Errorf("%s: %+v", c.line, r)
		}
	}
}

func TestCleanTakesTheKeyOut(t *testing.T) {
	t.Setenv(tokenName, "key-123")
	if got := clean("a key-123 b key-123"); got != "a [token removed] b [token removed]" {
		t.Error(got)
	}
	t.Setenv(tokenName, "")
	if got := clean("abc"); got != "abc" {
		t.Error(got)
	}
}

func TestReadHardCountsMoneyOfRunsThatAreNotValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.jsonl")
	if done, spent, _, err := readHard(path); err != nil || len(done) != 0 || spent != 0 {
		t.Fatal(done, spent, err)
	}
	if err := os.WriteFile(path, []byte("{\"task\":\"a\",\"arm\":\"none\",\"usd\":1}\n{\"task\":\"a\",\"arm\":\"aop\",\"usd\":0.5,\"invalid\":\"x\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	done, spent, _, err := readHard(path)
	if err != nil || len(done) != 1 || done[0] != "a|none" || spent != 1.5 {
		t.Fatal(done, spent, err)
	}
}
