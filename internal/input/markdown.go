package input

import (
	"bytes"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	articleRe = regexp.MustCompile(`(?s)<article class="day-desc">(.*?)</article>`)
	htmlTagRe = regexp.MustCompile(`(?s)<!--.*?-->|<(/?)([a-zA-Z][a-zA-Z0-9]*)([^>]*)>`)
	hrefRe    = regexp.MustCompile(`href="([^"]*)"`)
	spaceRe   = regexp.MustCompile(`\s+`)
	dayHeadRe = regexp.MustCompile(`(?m)^## --- (Day .*?) ---$`)
	subHeadRe = regexp.MustCompile(`(?m)^## --- (.*?) ---$`)
)

// HTMLToMarkdown converts the puzzle description articles of an AoC page
// (part one, plus part two once unlocked) into Markdown. It only understands
// the small HTML subset AoC uses.
func HTMLToMarkdown(page string) string {
	var parts []string
	for _, m := range articleRe.FindAllStringSubmatch(page, -1) {
		c := &mdConv{}
		c.convert(m[1])
		parts = append(parts, strings.TrimSpace(c.String()))
	}
	out := strings.Join(parts, "\n\n")
	out = dayHeadRe.ReplaceAllString(out, "# $1")
	out = subHeadRe.ReplaceAllString(out, "## $1")
	if out == "" {
		return ""
	}
	return out + "\n"
}

type mdConv struct {
	bytes.Buffer
	pre, code bool
	lists     []*mdList
	hrefs     []string
}

type mdList struct {
	ordered bool
	n       int
}

// blank ends the current block with an empty line.
func (c *mdConv) blank() {
	c.trimSpace()
	if c.Len() == 0 {
		return
	}
	for !bytes.HasSuffix(c.Bytes(), []byte("\n\n")) {
		c.WriteByte('\n')
	}
}

// newline ends the current line.
func (c *mdConv) newline() {
	c.trimSpace()
	if c.Len() > 0 && !bytes.HasSuffix(c.Bytes(), []byte("\n")) {
		c.WriteByte('\n')
	}
}

func (c *mdConv) trimSpace() {
	for c.Len() > 0 && c.Bytes()[c.Len()-1] == ' ' {
		c.Truncate(c.Len() - 1)
	}
}

func (c *mdConv) text(s string) {
	s = html.UnescapeString(s)
	if c.pre {
		c.WriteString(s)
		return
	}
	s = spaceRe.ReplaceAllString(s, " ")
	if c.Len() == 0 || bytes.HasSuffix(c.Bytes(), []byte("\n")) {
		s = strings.TrimLeft(s, " ")
	}
	c.WriteString(s)
}

func (c *mdConv) convert(src string) {
	last := 0
	for _, loc := range htmlTagRe.FindAllStringSubmatchIndex(src, -1) {
		c.text(src[last:loc[0]])
		last = loc[1]
		if loc[4] < 0 { // comment
			continue
		}
		closing := src[loc[2]:loc[3]] == "/"
		c.tag(strings.ToLower(src[loc[4]:loc[5]]), src[loc[6]:loc[7]], closing)
	}
	c.text(src[last:])
}

func (c *mdConv) tag(name, attrs string, closing bool) {
	if c.pre && name != "pre" { // verbatim: drop markup inside code blocks
		return
	}
	switch name {
	case "h2":
		c.blank()
		if !closing {
			c.WriteString("## ")
		}
	case "p":
		c.blank()
	case "pre":
		if closing {
			c.pre = false
			c.newline()
			c.WriteString("```")
			c.blank()
		} else {
			c.blank()
			c.WriteString("```\n")
			c.pre = true
		}
	case "code":
		if c.code != !closing {
			c.WriteByte('`')
			c.code = !closing
		}
	case "em":
		if !c.code {
			c.WriteString("**")
		}
	case "ul", "ol":
		if closing {
			if len(c.lists) > 0 {
				c.lists = c.lists[:len(c.lists)-1]
			}
		}
		if len(c.lists) == 0 {
			c.blank()
		} else {
			c.newline()
		}
		if !closing {
			c.lists = append(c.lists, &mdList{ordered: name == "ol"})
		}
	case "li":
		if closing || len(c.lists) == 0 {
			return
		}
		l := c.lists[len(c.lists)-1]
		l.n++
		c.newline()
		c.WriteString(strings.Repeat("  ", len(c.lists)-1))
		if l.ordered {
			c.WriteString(strconv.Itoa(l.n))
			c.WriteString(". ")
		} else {
			c.WriteString("- ")
		}
	case "a":
		if closing {
			if n := len(c.hrefs); n > 0 {
				c.WriteString("](")
				c.WriteString(c.hrefs[n-1])
				c.WriteByte(')')
				c.hrefs = c.hrefs[:n-1]
			}
			return
		}
		href := ""
		if m := hrefRe.FindStringSubmatch(attrs); m != nil {
			href = html.UnescapeString(m[1])
			if strings.HasPrefix(href, "/") {
				href = baseURL + href
			}
		}
		c.hrefs = append(c.hrefs, href)
		c.WriteByte('[')
	case "br":
		c.WriteString("\n")
	}
}
