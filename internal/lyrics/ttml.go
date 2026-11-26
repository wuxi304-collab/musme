package lyrics

import (
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"

	"musme/internal/music"
)

// ParseTTML reads the common TTML shape used by local lyric sidecars: timed
// <p> lines, with optional timed <span> children for word timing. It ignores
// styling, metadata and namespace prefixes, so files produced by different
// tools can be read without configuration.
func ParseTTML(text string) (*music.Lyrics, bool) {
	l, _, ok := ParseTTMLInfo(text)
	return l, ok
}

// ParseTTMLInfo is ParseTTML with the reason it could not read a file, or the
// format it did. A bad XML file says what the decoder complained about, rather
// than silently looking like a song with no words.
func ParseTTMLInfo(text string) (*music.Lyrics, Meta, bool) {
	dec := xml.NewDecoder(strings.NewReader(text))
	type span struct {
		begin, end, dur string
		text            string
	}
	type para struct {
		begin, end, dur string
		text            string
		spans           []span
	}
	var paras []para
	var cur *para
	var curSpan *span

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, Meta{Reason: err.Error()}, false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			attrs := make(map[string]string, len(t.Attr))
			for _, a := range t.Attr {
				attrs[a.Name.Local] = a.Value
			}
			switch t.Name.Local {
			case "p":
				cur = &para{begin: attrs["begin"], end: attrs["end"], dur: attrs["dur"]}
				paras = append(paras, *cur)
				// Store in the slice, then work on the stored copy below.
				cur = &paras[len(paras)-1]
			case "span":
				if cur != nil && curSpan == nil {
					curSpan = &span{begin: attrs["begin"], end: attrs["end"], dur: attrs["dur"]}
				}
			case "br":
				if cur != nil {
					if curSpan != nil {
						curSpan.text += " "
					} else {
						cur.text += " "
					}
				}
			}
		case xml.CharData:
			if cur != nil {
				if curSpan != nil {
					curSpan.text += string(t)
				} else {
					cur.text += string(t)
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "span":
				if cur != nil && curSpan != nil {
					cur.spans = append(cur.spans, *curSpan)
					curSpan = nil
				}
			case "p":
				cur, curSpan = nil, nil
			}
		}
	}

	var lines []music.LyricLine
	for _, p := range paras {
		start, ok := parseTTMLTime(p.begin)
		if !ok {
			continue
		}
		end, ok := parseTTMLTime(p.end)
		if !ok {
			if dur, has := parseTTMLTime(p.dur); has {
				end = start + dur
			}
		}
		line := music.LyricLine{Start: start, End: end}
		for _, s := range p.spans {
			wordStart, ok := parseTTMLTime(s.begin)
			if !ok {
				continue
			}
			wordEnd, ok := parseTTMLTime(s.end)
			if !ok {
				if dur, has := parseTTMLTime(s.dur); has {
					wordEnd = wordStart + dur
				} else if end > wordStart {
					wordEnd = end
				} else {
					wordEnd = wordStart + 350
				}
			}
			wordText := cleanTTMLText(s.text)
			if wordText == "" {
				continue
			}
			line.Words = append(line.Words, music.LyricWord{
				Start: wordStart, End: wordEnd, Text: wordText,
			})
			line.Text += wordText
		}
		if len(line.Words) == 0 {
			line.Text = cleanTTMLText(p.text)
		}
		if line.Text == "" {
			continue
		}
		if line.Start == 0 && len(line.Words) > 0 {
			line.Start = line.Words[0].Start
		}
		if line.End == 0 && len(line.Words) > 0 {
			line.End = line.Words[len(line.Words)-1].End
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return nil, Meta{Reason: "no timed paragraphs"}, false
	}
	return &music.Lyrics{Lines: lines, Format: "TTML"}, Meta{Format: "TTML"}, true
}

func cleanTTMLText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// parseTTMLTime accepts clock time (hh:mm:ss.sss or mm:ss.sss), seconds and
// milliseconds. TTML files in the wild use all three forms.
func parseTTMLTime(s string) (int64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, false
	}
	if strings.HasSuffix(s, "ms") {
		n, err := strconv.ParseFloat(strings.TrimSuffix(s, "ms"), 64)
		if err != nil {
			return 0, false
		}
		return int64(math.Round(n)), true
	}
	if strings.HasSuffix(s, "s") {
		n, err := strconv.ParseFloat(strings.TrimSuffix(s, "s"), 64)
		if err != nil {
			return 0, false
		}
		return int64(math.Round(n * 1000)), true
	}
	parts := strings.Split(s, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, false
	}
	var minutes, hours float64
	var secs string
	if len(parts) == 3 {
		h, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return 0, false
		}
		hours = h
		minutes, err = strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return 0, false
		}
		secs = parts[2]
	} else {
		m, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return 0, false
		}
		minutes = m
		secs = parts[1]
	}
	seconds, err := strconv.ParseFloat(secs, 64)
	if err != nil {
		return 0, false
	}
	total := (hours*60+minutes)*60 + seconds
	return int64(math.Round(total * 1000)), true
}
