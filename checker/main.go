// Command free-proxy-list collects public proxies, tests each one twice over
// HTTPS and writes the ones that pass to the proxies directory.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

func main() {
	out := flag.String("out", "..", "directory that holds README.md, assets/ and proxies/")
	sources := flag.String("sources", "sources.txt", "file listing the sources")
	workers := flag.Int("workers", 400, "proxies tested at the same time")
	timeout := flag.Duration("timeout", 8*time.Second, "time limit for one test")
	limit := flag.Int("limit", 0, "test only this many random candidates (0 = all)")
	minimum := flag.Int("min", 20, "keep the old list if fewer proxies pass")
	renderOnly := flag.Bool("render", false, "rebuild the files from the last result without testing")
	flag.Parse()
	if *renderOnly {
		if err := render(*out); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(*out, *sources, *workers, *timeout, *limit, *minimum); err != nil {
		log.Fatal(err)
	}
}

func run(out, sources string, workers int, timeout time.Duration, limit, minimum int) error {
	ctx := context.Background()
	candidates, err := collect(ctx, sources)
	if err != nil {
		return err
	}
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	if limit > 0 && len(candidates) > limit {
		candidates = candidates[:limit]
	}

	target, err := resolveTarget(ctx)
	if err != nil {
		return err
	}
	conf := &tls.Config{ServerName: testHost, MinVersion: tls.VersionTLS12}
	if err := checkDirect(ctx, conf, target, timeout); err != nil {
		return fmt.Errorf("test page is not reachable without a proxy, so results would be wrong: %w", err)
	}

	first := checkAll(ctx, candidates, target, conf, workers, timeout)
	log.Printf("first test: %d of %d passed", len(first), len(candidates))
	again := make([]candidate, 0, len(first))
	for c := range first {
		again = append(again, c)
	}
	second := checkAll(ctx, again, target, conf, workers, timeout)
	log.Printf("second test: %d of %d passed", len(second), len(again))

	if len(second) < minimum {
		return fmt.Errorf("only %d proxies passed (minimum %d): keeping the old list", len(second), minimum)
	}
	list := make([]proxy, 0, len(second))
	for c, r := range second {
		latency := max(r.latency, first[c].latency)
		list = append(list, proxy{
			Protocol:  c.Protocol,
			IP:        c.Addr.Addr().String(),
			Port:      c.Addr.Port(),
			Country:   r.country,
			ExitIP:    r.exitIP.String(),
			LatencyMS: latency.Milliseconds(),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].LatencyMS != list[j].LatencyMS {
			return list[i].LatencyMS < list[j].LatencyMS
		}
		return list[i].url() < list[j].url()
	})
	return write(out, list, len(candidates), time.Now().UTC())
}

func collect(ctx context.Context, path string) ([]candidate, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	seen := map[candidate]bool{}
	working := 0
	for sc := bufio.NewScanner(f); sc.Scan(); {
		fields := strings.Fields(sc.Text())
		if len(fields) != 2 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		body, err := fetch(ctx, fields[1])
		if err != nil {
			log.Printf("source skipped: %s: %v", fields[1], err)
			continue
		}
		found := parseList(fields[0], body)
		log.Printf("%6d %s", len(found), fields[1])
		if len(found) > 0 {
			working++
		}
		for _, c := range found {
			seen[c] = true
		}
	}
	if working == 0 {
		return nil, errors.New("no source returned any proxies")
	}
	list := make([]candidate, 0, len(seen))
	for c := range seen {
		list = append(list, c)
	}
	return list, nil
}

func fetch(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	return string(body), err
}

// parseList reads one ip:port or scheme://ip:port per line. Lines that are not
// a public IPv4 address with a port are ignored, so a bad source cannot make
// the checker connect to a private network.
func parseList(protocol, body string) []candidate {
	var list []candidate
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if _, rest, ok := strings.Cut(line, "://"); ok {
			line = rest
		}
		addr, err := netip.ParseAddrPort(line)
		if err != nil || addr.Port() == 0 || !isPublic(addr.Addr()) {
			continue
		}
		list = append(list, candidate{protocol, addr})
	}
	return list
}

var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

func isPublic(ip netip.Addr) bool {
	if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, p := range reserved {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

func resolveTarget(ctx context.Context) (netip.Addr, error) {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", testHost)
	if err != nil {
		return netip.Addr{}, err
	}
	return ips[0].Unmap(), nil
}

func checkDirect(ctx context.Context, conf *tls.Config, target netip.Addr, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", netip.AddrPortFrom(target, 443).String())
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = trace(ctx, tls.Client(conn, conf))
	return err
}

func checkAll(ctx context.Context, list []candidate, target netip.Addr, conf *tls.Config, workers int, timeout time.Duration) map[candidate]result {
	jobs := make(chan candidate)
	passed := make(map[candidate]result)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range jobs {
				res, err := check(ctx, c, target, conf, timeout)
				if err != nil {
					continue
				}
				mu.Lock()
				passed[c] = res
				mu.Unlock()
			}
		}()
	}
	for _, c := range list {
		jobs <- c
	}
	close(jobs)
	wg.Wait()
	return passed
}
