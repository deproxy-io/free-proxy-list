package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// window is how long a proxy stays on the list after its last pass.
const window = 24 * time.Hour

// report is the content of all.json. It is also the checker's memory: each run
// retests every proxy in it.
type report struct {
	UpdatedAt time.Time `json:"updated_at"`
	// Tested and Live describe the latest run, Count the whole list.
	Tested  int         `json:"tested"`
	Live    int         `json:"live"`
	Count   int         `json:"count"`
	Runs    []time.Time `json:"runs"`
	Proxies []entry     `json:"proxies"`
}

type entry struct {
	proxy
	// Live is true when the proxy passed in the latest run.
	Live       bool      `json:"live"`
	Score      int       `json:"score"`
	LastPassed time.Time `json:"last_passed"`
	// History has one digit per run, newest last: 0 failed, 1 passed, 2 passed
	// again when retested at once. The retest only feeds the score.
	History string `json:"history"`
}

func (p proxy) candidate() (candidate, error) {
	ip, err := netip.ParseAddr(p.IP)
	return candidate{p.Protocol, netip.AddrPortFrom(ip, p.Port)}, err
}

func load(out string) (report, error) {
	var last report
	data, err := os.ReadFile(filepath.Join(out, "proxies", "all.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return last, nil
	}
	if err != nil {
		return last, err
	}
	return last, json.Unmarshal(data, &last)
}

// addKnown puts the remembered proxies in the list of candidates to test.
func addKnown(candidates []candidate, last report) ([]candidate, error) {
	seen := make(map[candidate]bool, len(candidates))
	for _, c := range candidates {
		seen[c] = true
	}
	for _, p := range last.Proxies {
		c, err := p.candidate()
		if err != nil {
			return nil, err
		}
		if !seen[c] {
			candidates = append(candidates, c)
		}
	}
	return candidates, nil
}

// remember adds a run to the history and drops proxies that have not passed
// a test within the window.
func remember(last report, first, second map[candidate]result, tested int, now time.Time) (report, error) {
	now = now.Truncate(time.Second)
	next := report{UpdatedAt: now, Tested: tested, Live: len(first)}
	for _, t := range last.Runs {
		if now.Sub(t) < window {
			next.Runs = append(next.Runs, t)
		}
	}
	next.Runs = append(next.Runs, now)

	old := map[candidate]entry{}
	for _, p := range last.Proxies {
		c, err := p.candidate()
		if err != nil {
			return next, err
		}
		old[c] = p
	}
	for c := range first {
		if _, ok := old[c]; !ok {
			old[c] = entry{}
		}
	}
	for c, p := range old {
		r, passed := first[c]
		again, both := second[c]
		p.Live = passed
		switch {
		case both:
			p.History += "2"
			again.latency = max(again.latency, r.latency)
			p.proxy, p.LastPassed = newProxy(c, again), now
		case passed:
			p.History += "1"
			p.proxy, p.LastPassed = newProxy(c, r), now
		default:
			p.History += "0"
		}
		if now.Sub(p.LastPassed) >= window {
			continue
		}
		p.History = p.History[max(0, len(p.History)-len(next.Runs)):]
		p.Score = score(p.History)
		next.Proxies = append(next.Proxies, p)
	}
	sort.Slice(next.Proxies, func(i, j int) bool {
		a, b := next.Proxies[i], next.Proxies[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.LatencyMS != b.LatencyMS {
			return a.LatencyMS < b.LatencyMS
		}
		return a.url() < b.url()
	})
	next.Count = len(next.Proxies)
	return next, nil
}

// toJSON keeps one proxy per line, which is compact and gives short diffs.
func (r report) toJSON() ([]byte, error) {
	head := r
	head.Proxies = []entry{}
	data, err := json.Marshal(head)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.Write(bytes.TrimSuffix(data, []byte("]}")))
	for i, p := range r.Proxies {
		if i > 0 {
			buf.WriteByte(',')
		}
		row, err := json.Marshal(p)
		if err != nil {
			return nil, err
		}
		buf.WriteByte('\n')
		buf.Write(row)
	}
	buf.WriteString("\n]}\n")
	return buf.Bytes(), nil
}

// score estimates, in percent, the share of tests a proxy passes. Newer runs
// count more, and a short history is pulled towards the average free proxy so
// that one lucky pass does not rank above a long record.
func score(history string) int {
	const (
		decay       = 0.85
		priorTests  = 2.0
		priorPassed = 0.5
	)
	tests, passed, weight := priorTests, priorPassed, 1.0
	for i := len(history) - 1; i >= 0; i-- {
		n := float64(history[i] - '0')
		passed += weight * n
		// The second test only happens after the first one passes.
		if n == 0 {
			tests += weight
		} else {
			tests += 2 * weight
		}
		weight *= decay
	}
	return int(math.Round(100 * passed / tests))
}
