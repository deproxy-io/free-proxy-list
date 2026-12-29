package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseListKeepsOnlyPublicAddresses(t *testing.T) {
	body := "8.8.8.8:80\r\nsocks5://1.1.1.1:1080\n10.0.0.1:80\n127.0.0.1:80\n169.254.169.254:80\n100.64.0.1:80\n8.8.8.8:0\n8.8.8.8:99999\nexample.com:80\n[2606:4700::1]:80\n\n"
	got := parseList("http", body)
	if len(got) != 2 || got[0].Addr.String() != "8.8.8.8:80" || got[1].Addr.String() != "1.1.1.1:1080" {
		t.Fatalf("got %v", got)
	}
}

func TestParseTrace(t *testing.T) {
	r, err := parseTrace("ip=8.8.8.8\nloc=US\n")
	if err != nil || r.country != "US" || r.exitIP.String() != "8.8.8.8" {
		t.Fatalf("got %v, %v", r, err)
	}
	if r, _ := parseTrace("ip=8.8.8.8\nloc=T1\n"); r.country != "" {
		t.Fatalf("Tor counted as country %q", r.country)
	}
	if _, err := parseTrace("<html>login</html>"); err == nil {
		t.Fatal("accepted a page that is not the test page")
	}
}

// proxyServer speaks one proxy protocol and forwards to site.
func proxyServer(t *testing.T, protocol, site string) netip.AddrPort {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				switch protocol {
				case "http":
					buf := make([]byte, 1024)
					c.Read(buf)
					io.WriteString(c, "HTTP/1.1 200 OK\r\nX: y\r\n\r\n")
				case "socks4":
					io.ReadFull(c, make([]byte, 9))
					c.Write([]byte{0, 90, 0, 0, 0, 0, 0, 0})
				case "socks5":
					io.ReadFull(c, make([]byte, 3))
					c.Write([]byte{5, 0})
					io.ReadFull(c, make([]byte, 10))
					c.Write([]byte{5, 0, 0, 3, 2, 'a', 'b', 0, 0})
				}
				up, err := net.Dial("tcp", site)
				if err != nil {
					return
				}
				defer up.Close()
				go io.Copy(up, c)
				io.Copy(c, up)
			}()
		}
	}()
	return netip.MustParseAddrPort(l.Addr().String())
}

func TestCheck(t *testing.T) {
	site := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ip=8.8.8.8\nloc=US\n")
	}))
	defer site.Close()
	trusted := site.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	trusted.ServerName = "example.com" // the name in httptest's certificate
	target := netip.MustParseAddr("8.8.4.4")
	for _, protocol := range protocols {
		c := candidate{protocol, proxyServer(t, protocol, site.Listener.Addr().String())}
		r, err := check(context.Background(), c, target, trusted, 5*time.Second)
		if err != nil || r.country != "US" {
			t.Errorf("%s: got %v, %v", protocol, r, err)
		}
		// An interceptor presents a certificate the real client does not trust.
		if _, err := check(context.Background(), c, target, &tls.Config{ServerName: testHost}, 5*time.Second); err == nil {
			t.Errorf("%s: accepted a proxy with a false certificate", protocol)
		}
	}
}

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("top\n"+statsStart+"\nold\n"+statsEnd+"\nbottom\n"), 0o644)
	stale := filepath.Join(dir, "proxies", "countries", "FR.txt")
	os.MkdirAll(filepath.Dir(stale), 0o755)
	os.WriteFile(stale, []byte("old"), 0o644)
	list := []entry{
		{proxy: proxy{"http", "8.8.8.8", 80, "US", "8.8.8.8", 120}, Live: true, Score: 60, History: "2"},
		{proxy: proxy{"socks5", "1.1.1.1", 1080, "", "1.1.1.1", 300}, Score: 20, History: "10"},
	}
	if err := write(dir, report{UpdatedAt: time.Now().UTC(), Tested: 10, Live: 1, Count: 2, Proxies: list}); err != nil {
		t.Fatal(err)
	}
	if live, _ := os.ReadFile(filepath.Join(dir, "proxies", "live.txt")); string(live) != "http://8.8.8.8:80\n" {
		t.Errorf("live.txt = %q", live)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("old country file was kept")
	}
	all, _ := os.ReadFile(filepath.Join(dir, "proxies", "all.txt"))
	if string(all) != "http://8.8.8.8:80\nsocks5://1.1.1.1:1080\n" {
		t.Errorf("all.txt = %q", all)
	}
	for name := range themes {
		image, _ := os.ReadFile(filepath.Join(dir, "assets", "banner-"+name+".svg"))
		if err := xml.Unmarshal(image, new(struct{})); err != nil {
			t.Errorf("%s banner is not valid XML: %v", name, err)
		}
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	if err := render(dir); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, "README.md")); string(again) != string(readme) {
		t.Error("render changed the README")
	}
	if s := string(readme); !strings.HasPrefix(s, "top\n") || !strings.HasSuffix(s, "\nbottom\n") || strings.Contains(s, "old") || !strings.Contains(s, "**2 proxies passed our test in the last 24 hours**, and 1 of them") {
		t.Errorf("README = %s", s)
	}
}

func TestLitDots(t *testing.T) {
	const total = dotColumns * dotRows
	for _, c := range []struct{ working, tested, want int }{{0, 100, 0}, {0, 0, 0}, {1, 100000, 1}, {85, 11924, 2}, {50, 100, total / 2}, {100, 100, total}} {
		if got := len(litDots(total, c.working, c.tested)); got != c.want {
			t.Errorf("%d of %d: %d dots lit, want %d", c.working, c.tested, got, c.want)
		}
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestRemember(t *testing.T) {
	at := func(s string) candidate { return candidate{"http", netip.MustParseAddrPort(s)} }
	steady, flicker, gone := at("8.8.8.8:80"), at("1.1.1.1:80"), at("9.9.9.9:80")
	res := result{exitIP: netip.MustParseAddr("8.8.8.8"), country: "US", latency: time.Second}
	set := func(cs ...candidate) map[candidate]result {
		m := map[candidate]result{}
		for _, c := range cs {
			m[c] = res
		}
		return m
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var r report
	step := func(after time.Duration, first, second map[candidate]result) {
		t.Helper()
		var err error
		if r, err = remember(r, first, second, 100, start.Add(after)); err != nil {
			t.Fatal(err)
		}
		data, err := r.toJSON()
		if err != nil {
			t.Fatal(err)
		}
		r = report{}
		if err := json.Unmarshal(data, &r); err != nil {
			t.Fatalf("all.json is not valid: %v", err)
		}
	}
	step(0, set(steady, flicker, gone), set(steady))
	step(2*time.Hour, set(steady), set(steady))
	step(4*time.Hour, set(steady, flicker), set(steady))
	if r.Count != 3 || r.Proxies[0].IP != "8.8.8.8" || r.Proxies[0].History != "222" || !r.Proxies[0].Live {
		t.Fatalf("got %+v", r)
	}
	if r.Proxies[1].History != "101" || r.Proxies[2].Live || r.Proxies[2].History != "100" {
		t.Fatalf("got %+v", r)
	}
	if list, err := addKnown([]candidate{steady}, r); err != nil || len(list) != 3 {
		t.Fatalf("addKnown = %v, %v", list, err)
	}
	step(25*time.Hour, set(steady), set(steady))
	if r.Count != 2 || len(r.Runs) != 3 || r.Proxies[0].History != "222" || r.Proxies[1].History != "010" {
		t.Fatalf("after 25 hours: %+v", r)
	}
}

func TestScoreOrder(t *testing.T) {
	order := []string{"222222", "2", "1", "10", "1000"}
	for i := 1; i < len(order); i++ {
		if a, b := score(order[i-1]), score(order[i]); a <= b {
			t.Errorf("score(%s) = %d should beat score(%s) = %d", order[i-1], a, order[i], b)
		}
	}
}
