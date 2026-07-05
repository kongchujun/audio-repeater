package main

import (
	"regexp"
	"strconv"
	"strings"
)

type Subtitle struct {
	Index int     `json:"index"`
	Start float64 `json:"start"` // seconds
	End   float64 `json:"end"`   // seconds
	Text  string  `json:"text"`
}

// 00:01:02,345 --> 00:01:04,000  (also tolerates '.' as the ms separator)
var srtTimeRe = regexp.MustCompile(`(\d+):(\d{2}):(\d{2})[,.](\d{1,3})\s*-->\s*(\d+):(\d{2}):(\d{2})[,.](\d{1,3})`)

func srtSeconds(h, m, s, ms string) float64 {
	hi, _ := strconv.Atoi(h)
	mi, _ := strconv.Atoi(m)
	si, _ := strconv.Atoi(s)
	msi, _ := strconv.Atoi(ms)
	return float64(hi)*3600 + float64(mi)*60 + float64(si) + float64(msi)/1000
}

func parseSRT(content string) []Subtitle {
	content = strings.TrimPrefix(content, "\uFEFF") // BOM
	content = strings.ReplaceAll(content, "\r\n", "\n")
	subs := []Subtitle{}
	for _, block := range strings.Split(content, "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		var (
			times []string
			text  []string
		)
		for _, line := range lines {
			if times == nil {
				if m := srtTimeRe.FindStringSubmatch(line); m != nil {
					times = m
				}
				continue // skip the numeric counter line and anything before times
			}
			if line = strings.TrimSpace(line); line != "" {
				text = append(text, line)
			}
		}
		if times == nil || len(text) == 0 {
			continue
		}
		subs = append(subs, Subtitle{
			Index: len(subs),
			Start: srtSeconds(times[1], times[2], times[3], times[4]),
			End:   srtSeconds(times[5], times[6], times[7], times[8]),
			Text:  strings.Join(text, "\n"),
		})
	}
	return subs
}
