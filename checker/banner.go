package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// GitHub shows images without web fonts, so banner text is drawn from glyph
// outlines. geist.json holds the ASCII outlines of Geist (see geist-OFL.txt),
// keyed by weight and character, in units of 1/1000 em.
//
//go:embed data/geist.json
var geistJSON []byte

type glyph struct {
	Width int    `json:"w"`
	Path  string `json:"d"`
}

type theme struct {
	background, border, title, body, muted, dot, accent string
}

var themes = map[string]theme{
	"light": {"#FFFFFF", "#E2E8F0", "#0F172A", "#334155", "#64748B", "#CBD5E1", "#2563EB"},
	"dark":  {"#0B0F17", "#1F2937", "#F1F5F9", "#CBD5E1", "#94A3B8", "#334155", "#3B82F6"},
}

const (
	bannerWidth  = 1200
	bannerHeight = 320
	margin       = 64
	dotColumns   = 23
	dotRows      = 10
	dotGap       = 20
)

// banner draws the result of a run: every dot stands for an equal share of the
// tested proxies and the accent dots are the share that passed.
func banner(t theme, working, tested int, now time.Time) ([]byte, error) {
	var font map[string]map[string]glyph
	if err := json.Unmarshal(geistJSON, &font); err != nil {
		return nil, err
	}
	var b strings.Builder
	text := func(x, y, size float64, weight, color, s string) {
		scale := size / 1000
		fmt.Fprintf(&b, `<g fill="%s" transform="translate(%g %g) scale(%g %g)">`, color, x, y, scale, -scale)
		pen := 0
		for _, r := range s {
			g := font[weight][string(r)]
			if g.Path != "" {
				fmt.Fprintf(&b, `<path transform="translate(%d)" d="%s"/>`, pen, g.Path)
			}
			pen += g.Width
		}
		b.WriteString("</g>\n")
	}

	summary := fmt.Sprintf("%s of %s passed both tests", thousands(working), thousands(tested))
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%[1]d" height="%[2]d" viewBox="0 0 %[1]d %[2]d" role="img" aria-label="DeProxy free proxy list: %[3]s">`+"\n", bannerWidth, bannerHeight, summary)
	fmt.Fprintf(&b, `<rect x="1" y="1" width="%d" height="%d" rx="20" fill="%s" stroke="%s" stroke-width="2"/>`+"\n", bannerWidth-2, bannerHeight-2, t.background, t.border)

	fmt.Fprintf(&b, `<g transform="translate(60 44) scale(.875)" fill="none" stroke="#FFF" stroke-width="4" stroke-linecap="round"><rect x="4" y="4" width="56" height="56" rx="14" fill="%s" stroke="none"/><path d="M22 14V50M22 22H28C33 22 37 24 39 27M42 29C42.5 30 42.5 31 42.5 32C42.5 33 42 34 41.5 35M39 37C37 40 33 42 28 42H22"/><path stroke-width="3" d="M36 27H52M36 37H52"/></g>`+"\n", t.accent)
	text(128, 82, 30, "600", t.title, "DeProxy")
	text(margin-4, 178, 72, "600", t.title, "Free proxy list")
	text(margin, 230, 30, "400", t.body, summary)
	text(margin, 272, 20, "400", t.muted, now.Format("2 January 2006, 15:04")+" UTC")

	total := dotColumns * dotRows
	lit := litDots(total, working, tested)
	left := bannerWidth - margin - (dotColumns-1)*dotGap
	for i := range total {
		x, y := left+i%dotColumns*dotGap, 52+i/dotColumns*dotGap
		if lit[i] {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="8" fill="%s"/>`, x, y, t.accent)
		} else {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="3" fill="%s"/>`, x, y, t.dot)
		}
	}
	b.WriteString("\n")
	text(float64(left-3), 272, 20, "400", t.muted, fmt.Sprintf("1 dot = about %s proxies tested. Blue = working.", thousands(max(1, int(math.Round(float64(tested)/float64(total)))))))
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

// litDots spreads the working share over the field. At least one dot is lit
// when anything works.
func litDots(total, working, tested int) map[int]bool {
	lit := map[int]bool{}
	if working == 0 || tested == 0 {
		return lit
	}
	count := min(total, max(1, int(math.Round(float64(total)*float64(working)/float64(tested)))))
	// 89 is coprime with the 230 dots, so the walk never repeats a position.
	for i := range count {
		lit[(62+i*89)%total] = true
	}
	return lit
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
