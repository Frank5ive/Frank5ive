// Command assets draws every image used by the profile README as a self-contained
// SVG, so the page never depends on a third-party image service.
//
//	go run ./tools/assets
//
// Screenshots are read from assets/src/*.png and embedded into framed SVGs.
package main

import (
	"encoding/base64"
	"fmt"
	"html"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	deep   = "#062B3A" // banner and chrome
	panel  = "#0A3445"
	edge   = "#124A5E"
	cyan   = "#00ADD8" // Go's own colour
	ice    = "#F2FBFE"
	mist   = "#A9CBD6"
	amber  = "#FFB020" // the pulse
	fonts  = `ui-sans-serif, system-ui, -apple-system, 'Segoe UI', Roboto, 'Noto Sans', Helvetica, Arial, sans-serif`
	outDir = "assets"
)

func esc(s string) string { return html.EscapeString(s) }

func write(name, body string) {
	path := filepath.Join(outDir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %-26s %6.1f KB\n", path, float64(len(body))/1024)
}

// ---------- banner ----------

func banner() {
	const w, h, base = 1200, 380, 335.0
	// A heartbeat that flat-lines under the text and spikes on the open right side.
	type pt struct{ x, y float64 }
	pts := []pt{{0, base}}
	for _, x0 := range []float64{800, 950, 1100} {
		for _, o := range []pt{{-60, 0}, {-46, -13}, {-32, 0}, {-12, 0}, {-6, 20}, {5, -205}, {16, 45}, {24, 0}, {48, 0}, {64, -24}, {80, 0}} {
			pts = append(pts, pt{x0 + o.x, base + o.y})
		}
	}
	pts = append(pts, pt{w, base})
	var d strings.Builder
	length := 0.0
	for i, p := range pts {
		if i == 0 {
			fmt.Fprintf(&d, "M%.0f,%.0f", p.x, p.y)
			continue
		}
		fmt.Fprintf(&d, " L%.0f,%.0f", p.x, p.y)
		length += math.Hypot(p.x-pts[i-1].x, p.y-pts[i-1].y)
	}
	var grid strings.Builder
	for x := 0; x <= w; x += 40 {
		fmt.Fprintf(&grid, `<path d="M%d 0V%d"/>`, x, h)
	}
	for y := 0; y <= h; y += 40 {
		fmt.Fprintf(&grid, `<path d="M0 %d H%d"/>`, y, w)
	}
	phrases := []string{"Go APIs that stay simple.", "Real-time systems over WebSockets.", "Tools that ship as a single binary."}
	var ph strings.Builder
	for i, p := range phrases {
		fmt.Fprintf(&ph, `<text class="p p%d" x="72" y="262" font-size="27" fill="%s">%s</text>`, i+1, mist, esc(p))
	}
	write("banner.svg", fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t d">
<title id="t">Frank Gondwe, Software Engineer</title><desc id="d">Go APIs, real-time systems and single-binary tools. A heartbeat line runs across the banner.</desc>
<style>
text{font-family:%s}
.ecg{stroke-dasharray:%.0f;animation:draw 3.4s cubic-bezier(.3,.6,.2,1) .3s backwards}
@keyframes draw{from{stroke-dashoffset:%.0f}to{stroke-dashoffset:0}}
.p{opacity:0;animation:cycle 12s infinite}.p1{opacity:1}.p2{animation-delay:4s}.p3{animation-delay:8s}
@keyframes cycle{0%%{opacity:0;transform:translateY(10px)}5%%,28%%{opacity:1;transform:none}33%%,100%%{opacity:0}}
@media (prefers-reduced-motion:reduce){.ecg{animation:none}.p{animation:none}.p1{opacity:1}}
</style>
<rect width="%d" height="%d" fill="%s"/>
<g stroke="%s" stroke-opacity=".07" stroke-width="1" fill="none">%s</g>
<text x="72" y="150" font-size="98" font-weight="800" letter-spacing="-3" fill="%s">Frank Gondwe</text>
<text x="76" y="208" font-size="35" font-weight="600" fill="%s">Software Engineer</text>
%s
<path class="ecg" d="%s" fill="none" stroke="%s" stroke-width="3.5" stroke-linejoin="round" stroke-linecap="round"/>
<circle r="7" fill="%s" opacity="0"><set attributeName="opacity" to="1" begin="3.7s"/><animateMotion dur="6s" begin="3.7s" repeatCount="indefinite" path="%s"/></circle>
</svg>`, w, h, w, h, fonts, length+4, length+4, w, h, deep, cyan, grid.String(), ice, cyan, ph.String(), d.String(), cyan, amber, d.String()))
}

// ---------- language bar ----------

type lang struct {
	name  string
	pct   float64
	color string
}

func languages() {
	// Snapshot of the public repositories I wrote (forks excluded), December 2026.
	langs := []lang{
		{"Go", 43.0, cyan}, {"C++", 26.2, "#F34B7D"}, {"JavaScript", 16.0, "#F1E05A"},
		{"Go templates", 6.3, "#7FD6EC"}, {"CSS", 3.7, "#8B6BC9"}, {"Other", 4.8, "#5E8493"},
	}
	const w, barX, barW = 880, 40.0, 800.0
	var bar, legend strings.Builder
	x := barX
	for _, l := range langs {
		seg := barW * l.pct / 100
		fmt.Fprintf(&bar, `<rect x="%.1f" y="74" width="%.1f" height="18" fill="%s"/>`, x, seg+0.6, l.color)
		x += seg
	}
	for i, l := range langs {
		col, row := i%3, i/3
		lx, ly := 40+col*270, 134+row*30
		fmt.Fprintf(&legend, `<circle cx="%d" cy="%d" r="6" fill="%s"/><text x="%d" y="%d" font-size="16" fill="%s"><tspan font-weight="700" fill="%s">%s</tspan>  %.1f%%</text>`,
			lx, ly-5, l.color, lx+16, ly, mist, ice, esc(l.name), l.pct)
	}
	write("languages.svg", fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d 210" width="%d" height="210" role="img" aria-label="Language mix: Go 43 percent, C++ 26 percent, JavaScript 16 percent">
<style>text{font-family:%s}</style>
<rect x=".5" y=".5" width="%d" height="209" rx="16" fill="%s" stroke="%s"/>
<text x="40" y="44" font-size="22" font-weight="700" fill="%s">Where my code lives</text>
<text x="%d" y="44" font-size="13" text-anchor="end" fill="%s">Public repos I wrote, forks excluded. Snapshot, Dec 2026.</text>
<clipPath id="r"><rect x="%.0f" y="74" width="%.0f" height="18" rx="9"/></clipPath><g clip-path="url(#r)">%s</g>
%s
</svg>`, w, w, fonts, w-1, panel, edge, ice, w-40, mist, barX, barW, bar.String(), legend.String()))
}

// ---------- project cards ----------

type card struct {
	file, name, desc string
	langs            []lang
}

func wrap(s string, max int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && len(cur)+1+len(w) > max {
			lines = append(lines, cur)
			cur = w
		} else if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
	}
	return append(lines, cur)
}

func cards() []card {
	goL, cpp, js := lang{"Go", 0, cyan}, lang{"C++", 0, "#F34B7D"}, lang{"JavaScript", 0, "#F1E05A"}
	cs := []card{
		{"goforge", "Goforge", "Generate production-ready Go REST APIs: tested CRUD, four databases, CI and Docker, built for AI agents too.", []lang{goL}},
		{"sysmon", "BasicSystemMonitor", "A configurable terminal system monitor on Bubble Tea: CPU, RAM, disk, network and a sortable process list.", []lang{goL}},
		{"chat", "ChatApp-in-GO", "Real-time chat over WebSockets with presence and private chats, in Go with a vanilla JavaScript front end.", []lang{goL, js}},
		{"transacrion", "Transacrion", "Node.js auth and proxy in front of a C++ Crow service for high-precision financial transactions, on MySQL.", []lang{cpp, js}},
		{"agents", "BuildingAgents", "A reusable framework for building AI agents that can be repurposed quickly for different use cases.", []lang{js}},
		{"auth", "Auth_Service", "Node.js auth microservice on Prisma: email OTP, JWT token refresh, rate limiting and secure cookies.", []lang{js}},
	}
	for _, c := range cs {
		var lines strings.Builder
		for i, l := range wrap(c.desc, 60) {
			fmt.Fprintf(&lines, `<text x="34" y="%d" font-size="15.5" fill="%s">%s</text>`, 86+i*23, mist, esc(l))
		}
		var chips strings.Builder
		cx := 34
		for _, l := range c.langs {
			fmt.Fprintf(&chips, `<circle cx="%d" cy="165" r="6" fill="%s"/><text x="%d" y="170" font-size="14" font-weight="600" fill="%s">%s</text>`, cx+6, l.color, cx+18, ice, esc(l.name))
			cx += 36 + len(l.name)*8
		}
		write("card-"+c.file+".svg", fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 560 188" width="560" height="188" role="img" aria-label="%s: %s">
<style>text{font-family:%s}</style>
<rect x=".5" y=".5" width="559" height="187" rx="16" fill="%s" stroke="%s"/>
<rect x="0" y="26" width="5" height="136" rx="2.5" fill="%s"/>
<text x="34" y="52" font-size="24" font-weight="800" letter-spacing="-.4" fill="%s">%s</text>
%s%s</svg>`, esc(c.name), esc(c.desc), fonts, panel, edge, c.langs[0].color, ice, esc(c.name), lines.String(), chips.String()))
	}
	return cs
}

// ---------- chips and buttons ----------

func chips(name string, groups [][]string) {
	const lineH = 44.0
	var b strings.Builder
	w := 0.0
	for gi, g := range groups {
		x := 0.0
		for _, t := range g {
			cw := float64(len(t))*8.6 + 30
			fill, stroke, ink := panel, edge, ice
			if gi == 0 && t == "Go" { // the headline language
				fill, stroke, ink = cyan, cyan, deep
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="32" rx="16" fill="%s" stroke="%s"/><text x="%.1f" y="%.1f" font-size="14.5" font-weight="700" text-anchor="middle" fill="%s">%s</text>`,
				x+.5, float64(gi)*lineH+.5, cw, fill, stroke, x+cw/2, float64(gi)*lineH+21, ink, esc(t))
			x += cw + 10
		}
		w = math.Max(w, x-10)
	}
	h := int(float64(len(groups))*lineH) - 12
	write(name, fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %d" width="%.0f" height="%d" role="img" aria-label="Tools"><style>text{font-family:%s}</style>%s</svg>`, w+2, h, w+2, h, fonts, b.String()))
}

func button(file, label, fill string) {
	w := float64(len(label))*10 + 64
	write(file, fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f 44" width="%.0f" height="44" role="img" aria-label="%s"><style>text{font-family:%s}</style>
<rect width="%.0f" height="44" rx="22" fill="%s"/><text x="%.1f" y="28.5" font-size="16" font-weight="700" text-anchor="middle" fill="#fff">%s</text></svg>`, w, w, esc(label), fonts, w, fill, w/2, esc(label)))
}

// ---------- framed screenshots ----------

func shot(name, url string) {
	raw, err := os.ReadFile(filepath.Join(outDir, "src", name+".png"))
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := png.DecodeConfig(strings.NewReader(string(raw)))
	if err != nil {
		log.Fatal(err)
	}
	const bar = 52
	w, h := cfg.Width, cfg.Height+bar
	write("shot-"+name+".svg", fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-label="Pulseboard %s page">
<style>text{font-family:%s}</style>
<clipPath id="c"><rect width="%d" height="%d" rx="18"/></clipPath>
<g clip-path="url(#c)"><rect width="%d" height="%d" fill="%s"/>
<circle cx="32" cy="26" r="7.5" fill="#FF5F57"/><circle cx="58" cy="26" r="7.5" fill="#FEBC2E"/><circle cx="84" cy="26" r="7.5" fill="#28C840"/>
<rect x="%d" y="11" width="460" height="30" rx="15" fill="%s"/><text x="%d" y="31" font-size="15" text-anchor="middle" fill="%s">%s</text>
<image href="data:image/png;base64,%s" y="%d" width="%d" height="%d"/></g>
<rect x=".75" y=".75" width="%d" height="%d" rx="17.5" fill="none" stroke="%s" stroke-width="1.5"/></svg>`,
		w, h, w, h, esc(name), fonts, w, h, w, h, deep, w/2-230, panel, w/2, mist, esc(url), base64.StdEncoding.EncodeToString(raw), bar, cfg.Width, cfg.Height, w-2, h-2, edge))
}

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	banner()
	languages()
	cards()
	chips("stack.svg", [][]string{
		{"Go", "C++", "C", "JavaScript", "Python"},
		{"Node.js", "React", "Prisma", "WebSockets"},
		{"SQLite", "PostgreSQL", "MySQL", "Docker", "Git"},
	})
	button("btn-linkedin.svg", "LinkedIn", "#0A66C2")
	button("btn-x.svg", "X", "#111111")
	shot("today", "pulseboard · localhost:8787/today")
	shot("insights", "pulseboard · localhost:8787/insights")
	shot("tickets", "pulseboard · localhost:8787/tickets")
}
