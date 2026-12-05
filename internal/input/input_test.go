package input

import "testing"

func TestNormalize(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"a\nb\n":     "a\nb",
		"a\r\nb\r\n": "a\nb",
		"a\n\n\n":    "a",
		"":           "",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q)=%q want %q", in, got, want)
		}
	}
}

const samplePage = `<article class="day-desc"><h2>--- Day 2: Gift &amp; Shop ---</h2>
<p>Some text with <code>inline</code> code.</p>
<pre><code>not this one</code></pre>
<p>For example:</p>
<pre><code>11-22,95-115
998-1012</code></pre>
</article>`

func TestParsePuzzle(t *testing.T) {
	t.Parallel()
	p := ParsePuzzle(samplePage)
	if p.Title != "Gift & Shop" {
		t.Errorf("title = %q", p.Title)
	}
	if p.Example != "11-22,95-115\n998-1012" {
		t.Errorf("example = %q", p.Example)
	}
}

func TestUnlockTime(t *testing.T) {
	t.Parallel()
	u := UnlockTime(2025, 3)
	if u.UTC().Hour() != 5 || u.UTC().Day() != 3 {
		t.Errorf("unlock should be 05:00 UTC on Dec 3, got %v", u.UTC())
	}
}
