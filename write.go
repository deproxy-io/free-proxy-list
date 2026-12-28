package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type proxy struct {
	Protocol  string `json:"protocol"`
	IP        string `json:"ip"`
	Port      uint16 `json:"port"`
	Country   string `json:"country"`
	ExitIP    string `json:"exit_ip"`
	LatencyMS int64  `json:"latency_ms"`
}

func (p proxy) address() string { return p.IP + ":" + strconv.Itoa(int(p.Port)) }
func (p proxy) url() string     { return p.Protocol + "://" + p.address() }

const (
	statsStart = "<!-- stats:start -->"
	statsEnd   = "<!-- stats:end -->"
)

var protocols = []string{"http", "socks4", "socks5"}

func write(out string, list []proxy, tested int, now time.Time) error {
	files := map[string][]byte{}
	byProtocol := map[string][]string{}
	byCountry := map[string][]string{}
	var all []string
	for _, p := range list {
		all = append(all, p.url())
		byProtocol[p.Protocol] = append(byProtocol[p.Protocol], p.address())
		if p.Country != "" {
			byCountry[p.Country] = append(byCountry[p.Country], p.url())
		}
	}
	files["all.txt"] = lines(all)
	for _, name := range protocols {
		files[name+".txt"] = lines(byProtocol[name])
	}
	for code, urls := range byCountry {
		files["countries/"+code+".txt"] = lines(urls)
	}

	data, err := json.MarshalIndent(struct {
		UpdatedAt string  `json:"updated_at"`
		Tested    int     `json:"tested"`
		Working   int     `json:"working"`
		Proxies   []proxy `json:"proxies"`
	}{now.Format(time.RFC3339), tested, len(list), list}, "", " ")
	if err != nil {
		return err
	}
	files["all.json"] = append(data, '\n')
	if files["all.csv"], err = toCSV(list); err != nil {
		return err
	}

	readmePath := filepath.Join(out, "README.md")
	readme, err := os.ReadFile(readmePath)
	if err != nil {
		return err
	}
	readme, err = replaceStats(readme, stats(byProtocol, byCountry, len(list), tested, now))
	if err != nil {
		return err
	}

	// Countries with no working proxy left must not keep an old file.
	dir := filepath.Join(out, "proxies")
	if err := os.RemoveAll(filepath.Join(dir, "countries")); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "countries"), 0o755); err != nil {
		return err
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), content, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(readmePath, readme, 0o644)
}

func lines(items []string) []byte {
	if len(items) == 0 {
		return nil
	}
	return []byte(strings.Join(items, "\n") + "\n")
}

func toCSV(list []proxy) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	rows := [][]string{{"protocol", "ip", "port", "country", "exit_ip", "latency_ms"}}
	for _, p := range list {
		rows = append(rows, []string{p.Protocol, p.IP, strconv.Itoa(int(p.Port)), p.Country, p.ExitIP, strconv.FormatInt(p.LatencyMS, 10)})
	}
	err := w.WriteAll(rows)
	return buf.Bytes(), err
}

func stats(byProtocol, byCountry map[string][]string, working, tested int, now time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**%d working proxies** out of %d tested. Last check: %s UTC.\n\n", working, tested, now.Format("2 January 2006, 15:04"))
	b.WriteString("| List | Proxies | File |\n|---|---:|---|\n")
	fmt.Fprintf(&b, "| All | %d | [txt](proxies/all.txt) · [json](proxies/all.json) · [csv](proxies/all.csv) |\n", working)
	for _, name := range protocols {
		fmt.Fprintf(&b, "| %s | %d | [txt](proxies/%s.txt) |\n", strings.ToUpper(name), len(byProtocol[name]), name)
	}
	codes := make([]string, 0, len(byCountry))
	for code := range byCountry {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool {
		if a, b := len(byCountry[codes[i]]), len(byCountry[codes[j]]); a != b {
			return a > b
		}
		return codes[i] < codes[j]
	})
	fmt.Fprintf(&b, "\n<details>\n<summary>By country (%d)</summary>\n\n| Country | Proxies |\n|---|---:|\n", len(codes))
	for _, code := range codes {
		fmt.Fprintf(&b, "| [%[1]s](proxies/countries/%[1]s.txt) | %[2]d |\n", code, len(byCountry[code]))
	}
	b.WriteString("\n</details>")
	return b.String()
}

func replaceStats(readme []byte, content string) ([]byte, error) {
	text := string(readme)
	before, rest, ok := strings.Cut(text, statsStart)
	_, after, ok2 := strings.Cut(rest, statsEnd)
	if !ok || !ok2 {
		return nil, fmt.Errorf("README.md needs %s and %s", statsStart, statsEnd)
	}
	return []byte(before + statsStart + "\n" + content + "\n" + statsEnd + after), nil
}
