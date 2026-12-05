package input

import "testing"

func TestHTMLToMarkdown(t *testing.T) {
	t.Parallel()
	page := `<main><article class="day-desc"><h2>--- Day 2: Gift &amp; Shop ---</h2>
<p>You see <em>two</em> things, <code>a<em>b</em></code>, and a <a href="/2025/day/2/input" target="_blank">link</a>.</p>
<pre><code>11-22
<em>95</em>-115
</code></pre>
<ul>
<li>one <code>x</code></li>
<li>two</li>
</ul>
</article>
<article class="day-desc"><h2 id="part2">--- Part Two ---</h2>
<p>Now <span title="hint">more</span>.</p></article></main>`
	want := "# Day 2: Gift & Shop\n\n" +
		"You see **two** things, `ab`, and a [link](https://adventofcode.com/2025/day/2/input).\n\n" +
		"```\n11-22\n95-115\n```\n\n" +
		"- one `x`\n- two\n\n" +
		"## Part Two\n\nNow more.\n"
	if got := HTMLToMarkdown(page); got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestHTMLToMarkdownEmpty(t *testing.T) {
	t.Parallel()
	if got := HTMLToMarkdown("<html>log in</html>"); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
