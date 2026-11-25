package lyrics

import "testing"

// TTML sidecars keep line and word timings across clock, seconds and
// millisecond notations.
func TestParseTTML(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<tt xmlns="http://www.w3.org/ns/ttml">
  <body><div>
    <p begin="00:00:01.000" end="00:00:03.500">First line</p>
    <p begin="00:00:04.000" end="4.8s"><span begin="4s" end="4.3s">Hel</span><span begin="4.3s" end="4.8s">lo</span></p>
    <p begin="1234ms" dur="2s">Milliseconds</p>
  </div></body>
</tt>`

	got, ok := ParseTTML(input)
	if !ok || len(got.Lines) != 3 {
		t.Fatalf("ParseTTML returned %v, %+v", ok, got)
	}
	if l := got.Lines[0]; l.Start != 1000 || l.End != 3500 || l.Text != "First line" {
		t.Errorf("first line = %+v", l)
	}
	if l := got.Lines[1]; l.Text != "Hello" || l.Start != 4000 || l.End != 4800 || len(l.Words) != 2 {
		t.Fatalf("second line = %+v", l)
	} else if l.Words[0].Start != 4000 || l.Words[0].End != 4300 || l.Words[1].Start != 4300 || l.Words[1].End != 4800 {
		t.Errorf("second line words = %+v", l.Words)
	}
	if l := got.Lines[2]; l.Start != 1234 || l.End != 3234 || l.Text != "Milliseconds" {
		t.Errorf("third line = %+v", l)
	}
}

// Malformed or untimed TTML must not be presented as timed lyrics.
func TestParseTTMLRejectsUntimed(t *testing.T) {
	if got, ok := ParseTTML(`<tt><body><div><p>no timing</p></div></body></tt>`); ok {
		t.Fatalf("untimed TTML should be rejected: %+v", got)
	}
}
