package main

import (
	"context"
	"crypto/tls"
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
	list := []proxy{{"http", "8.8.8.8", 80, "US", "8.8.8.8", 120}, {"socks5", "1.1.1.1", 1080, "", "1.1.1.1", 300}}
	if err := write(dir, list, 10, time.Now()); err != nil {
		t.Fatal(err)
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
	if s := string(readme); !strings.HasPrefix(s, "top\n") || !strings.HasSuffix(s, "\nbottom\n") || strings.Contains(s, "old") || !strings.Contains(s, "**2 working proxies** out of 10") {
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
