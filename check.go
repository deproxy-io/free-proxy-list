package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// The test page is served by Cloudflare's edge. It reports the IP address and
// country that the request arrived from.
const (
	testHost = "deproxy.io"
	testPath = "/cdn-cgi/trace"
)

type candidate struct {
	Protocol string
	Addr     netip.AddrPort
}

type result struct {
	exitIP  netip.Addr
	country string
	latency time.Duration
}

// check opens an HTTPS connection to the test page through the proxy. The
// certificate is verified, so a proxy that intercepts encrypted traffic fails.
func check(ctx context.Context, c candidate, target netip.Addr, roots *tls.Config, timeout time.Duration) (result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", c.Addr.String())
	if err != nil {
		return result{}, err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return result{}, err
	}

	dest := netip.AddrPortFrom(target, 443)
	switch c.Protocol {
	case "http":
		err = connectHTTP(conn)
	case "socks4":
		err = connectSOCKS4(conn, dest)
	case "socks5":
		err = connectSOCKS5(conn, dest)
	default:
		err = fmt.Errorf("unknown protocol %q", c.Protocol)
	}
	if err != nil {
		return result{}, err
	}

	res, err := trace(ctx, tls.Client(conn, roots))
	res.latency = time.Since(start)
	return res, err
}

func trace(ctx context.Context, conn *tls.Conn) (result, error) {
	if err := conn.HandshakeContext(ctx); err != nil {
		return result{}, err
	}
	if _, err := fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUser-Agent: deproxy-list-checker\r\nConnection: close\r\n\r\n", testPath, testHost); err != nil {
		return result{}, err
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		return result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result{}, fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return result{}, err
	}
	return parseTrace(string(body))
}

func parseTrace(body string) (result, error) {
	var res result
	for _, line := range strings.Split(body, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "ip":
			ip, err := netip.ParseAddr(value)
			if err != nil {
				return result{}, err
			}
			res.exitIP = ip
		case "loc":
			// XX means unknown and T1 means Tor: neither is a country.
			if len(value) == 2 && value != "XX" && isLetter(value[0]) && isLetter(value[1]) {
				res.country = value
			}
		}
	}
	if !res.exitIP.IsValid() {
		return result{}, errors.New("no exit IP in response")
	}
	return res, nil
}

func isLetter(b byte) bool { return b >= 'A' && b <= 'Z' }

func connectHTTP(conn net.Conn) error {
	if _, err := fmt.Fprintf(conn, "CONNECT %[1]s:443 HTTP/1.1\r\nHost: %[1]s:443\r\n\r\n", testHost); err != nil {
		return err
	}
	// Read one byte at a time so no TLS bytes after the headers are swallowed.
	var head []byte
	b := make([]byte, 1)
	for !strings.HasSuffix(string(head), "\r\n\r\n") {
		if len(head) >= 8192 {
			return errors.New("CONNECT response too long")
		}
		if _, err := io.ReadFull(conn, b); err != nil {
			return err
		}
		head = append(head, b[0])
	}
	fields := strings.Fields(string(head))
	if len(fields) < 2 || !strings.HasPrefix(fields[0], "HTTP/1.") || fields[1] != "200" {
		return errors.New("CONNECT refused")
	}
	return nil
}

func connectSOCKS4(conn net.Conn, dest netip.AddrPort) error {
	ip := dest.Addr().As4()
	req := binary.BigEndian.AppendUint16([]byte{4, 1}, dest.Port())
	req = append(append(req, ip[:]...), 0)
	if _, err := conn.Write(req); err != nil {
		return err
	}
	var reply [8]byte
	if _, err := io.ReadFull(conn, reply[:]); err != nil {
		return err
	}
	if reply[0] != 0 || reply[1] != 90 {
		return errors.New("SOCKS4 refused")
	}
	return nil
}

func connectSOCKS5(conn net.Conn, dest netip.AddrPort) error {
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return err
	}
	var method [2]byte
	if _, err := io.ReadFull(conn, method[:]); err != nil {
		return err
	}
	if method != [2]byte{5, 0} {
		return errors.New("SOCKS5 needs a login")
	}
	ip := dest.Addr().As4()
	req := append([]byte{5, 1, 0, 1}, ip[:]...)
	if _, err := conn.Write(binary.BigEndian.AppendUint16(req, dest.Port())); err != nil {
		return err
	}
	var head [4]byte
	if _, err := io.ReadFull(conn, head[:]); err != nil {
		return err
	}
	if head[0] != 5 || head[1] != 0 {
		return errors.New("SOCKS5 refused")
	}
	var size int
	switch head[3] {
	case 1:
		size = 4
	case 4:
		size = 16
	case 3:
		var n [1]byte
		if _, err := io.ReadFull(conn, n[:]); err != nil {
			return err
		}
		size = int(n[0])
	default:
		return errors.New("SOCKS5 bad reply")
	}
	_, err := io.ReadFull(conn, make([]byte, size+2))
	return err
}
