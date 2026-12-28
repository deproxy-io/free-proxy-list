package main

import (
	"bytes"
	_ "embed"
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

//go:embed data/countries.json
var countriesJSON []byte

// report is the content of all.json.
type report struct {
	UpdatedAt time.Time `json:"updated_at"`
	Tested    int       `json:"tested"`
	Working   int       `json:"working"`
	Proxies   []proxy   `json:"proxies"`
}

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

	data, err := json.MarshalIndent(report{now.Truncate(time.Second), tested, len(list), list}, "", " ")
	if err != nil {
		return err
	}
	files["all.json"] = append(data, '\n')
	if files["all.csv"], err = toCSV(list); err != nil {
		return err
	}

	images := map[string][]byte{}
	for name, t := range themes {
		if images[name], err = banner(t, len(list), tested, now); err != nil {
			return err
		}
	}

	readmePath := filepath.Join(out, "README.md")
	readme, err := os.ReadFile(readmePath)
	if err != nil {
		return err
	}
	content, err := stats(byProtocol, byCountry, len(list), tested, now)
	if err != nil {
		return err
	}
	if readme, err = replaceStats(readme, content); err != nil {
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
	assets := filepath.Join(out, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		return err
	}
	for name, image := range images {
		if err := os.WriteFile(filepath.Join(assets, "banner-"+name+".svg"), image, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(readmePath, readme, 0o644)
}

// render rebuilds every file from the last saved result, without testing.
func render(out string) error {
	data, err := os.ReadFile(filepath.Join(out, "proxies", "all.json"))
	if err != nil {
		return err
	}
	var last report
	if err := json.Unmarshal(data, &last); err != nil {
		return err
	}
	return write(out, last.Proxies, last.Tested, last.UpdatedAt)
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

func stats(byProtocol, byCountry map[string][]string, working, tested int, now time.Time) (string, error) {
	var names map[string]string
	if err := json.Unmarshal(countriesJSON, &names); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "**%s working proxies** out of %s tested. Last check: %s UTC.\n\n", thousands(working), thousands(tested), now.Format("2 January 2006, 15:04"))
	b.WriteString("| List | Proxies | Download |\n|:---|---:|:---|\n")
	fmt.Fprintf(&b, "| **All** | **%s** | [TXT](proxies/all.txt) · [JSON](proxies/all.json) · [CSV](proxies/all.csv) |\n", thousands(working))
	for _, name := range protocols {
		fmt.Fprintf(&b, "| %s | %s | [TXT](proxies/%s.txt) |\n", strings.ToUpper(name), thousands(len(byProtocol[name])), name)
	}

	codes := make([]string, 0, len(byCountry))
	for code := range byCountry {
		codes = append(codes, code)
		if names[code] == "" {
			names[code] = code
		}
	}
	sort.Slice(codes, func(i, j int) bool {
		if a, b := len(byCountry[codes[i]]), len(byCountry[codes[j]]); a != b {
			return a > b
		}
		return names[codes[i]] < names[codes[j]]
	})
	links := make([]string, len(codes))
	for i, code := range codes {
		links[i] = fmt.Sprintf("[%s](proxies/countries/%s.txt) %d", names[code], code, len(byCountry[code]))
	}
	fmt.Fprintf(&b, "\n### By country\n\n%s", strings.Join(links, " · "))
	return b.String(), nil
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
