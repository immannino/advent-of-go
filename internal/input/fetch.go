package input

import (
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const baseURL = "https://adventofcode.com"

// Client talks to adventofcode.com with a session cookie.
type Client struct {
	Session string
	HTTP    *http.Client
	// UserAgent identifies this tool. AoC asks automated clients to identify
	// themselves; set AOC_USER_AGENT to add your own contact details.
	UserAgent string
}

// ErrNoSession is returned when no session cookie can be found.
var ErrNoSession = errors.New("no AoC session cookie: set AOC_SESSION, or put it in .aoc_session or ~/.config/aoc/session")

// NewClient finds the session cookie (env, ./.aoc_session, ~/.config/aoc/session).
func NewClient() (*Client, error) {
	s := strings.TrimSpace(os.Getenv("AOC_SESSION"))
	if s == "" {
		var candidates []string
		if root, err := Root(); err == nil {
			candidates = append(candidates, filepath.Join(root, ".aoc_session"))
		}
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates, filepath.Join(home, ".config", "aoc", "session"))
		}
		for _, c := range candidates {
			if b, err := os.ReadFile(c); err == nil && strings.TrimSpace(string(b)) != "" {
				s = strings.TrimSpace(string(b))
				break
			}
		}
	}
	if s == "" {
		return nil, ErrNoSession
	}
	ua := os.Getenv("AOC_USER_AGENT")
	if ua == "" {
		ua = "advent-of-go-cli (personal puzzle runner)"
	}
	return &Client{Session: s, UserAgent: ua, HTTP: &http.Client{Timeout: 20 * time.Second}}, nil
}

// UnlockTime is when a puzzle is released: midnight EST (UTC-5) on Dec <day>.
func UnlockTime(year, day int) time.Time {
	return time.Date(year, time.December, day, 0, 0, 0, 0, time.FixedZone("EST", -5*3600))
}

// Unlocked reports whether the puzzle has been released yet.
func Unlocked(year, day int) bool { return !time.Now().Before(UnlockTime(year, day)) }

func (c *Client) get(path string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Cookie", "session="+c.Session)
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		return string(body), nil
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized:
		return "", errors.New("AoC rejected the session cookie (expired? log in again and copy a fresh one)")
	case resp.StatusCode == http.StatusNotFound:
		return "", fmt.Errorf("%w: %s (not released yet?)", ErrNotFound, path)
	default:
		return "", fmt.Errorf("GET %s: %s", path, resp.Status)
	}
}

// FetchInput downloads and saves the puzzle input. Returns false if it was
// already cached and force is not set.
func (c *Client) FetchInput(year, day int, force bool) (bool, error) {
	p, err := InputPath(year, day)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(p); err == nil && !force {
		return false, nil
	}
	if !Unlocked(year, day) {
		return false, fmt.Errorf("%d day %d unlocks %s", year, day, UnlockTime(year, day).Format(time.RFC1123))
	}
	body, err := c.get(fmt.Sprintf("/%d/day/%d/input", year, day))
	if err != nil {
		return false, err
	}
	return Write(p, body, true)
}

// Puzzle is the scraped description page.
type Puzzle struct {
	Title    string // e.g. "Gift Shop"
	Example  string // best-guess example input, may be empty
	Markdown string // the puzzle text (every unlocked part) as Markdown
}

var (
	titleRe = regexp.MustCompile(`<h2>--- Day \d+: (.*?) ---</h2>`)
	preRe   = regexp.MustCompile(`(?s)<pre><code>(.*?)</code></pre>`)
	tagRe   = regexp.MustCompile(`<[^>]+>`)
)

// ParsePuzzle extracts the title and a best-guess example from puzzle HTML.
// The example is the first code block after the first "for example" phrase,
// which is right for most (not all) puzzles; always eyeball it.
func ParsePuzzle(page string) Puzzle {
	p := Puzzle{Markdown: HTMLToMarkdown(page)}
	if m := titleRe.FindStringSubmatch(page); m != nil {
		p.Title = html.UnescapeString(tagRe.ReplaceAllString(m[1], ""))
	}
	search := page
	if i := strings.Index(strings.ToLower(page), "for example"); i >= 0 {
		search = page[i:]
	}
	if m := preRe.FindStringSubmatch(search); m != nil {
		p.Example = html.UnescapeString(tagRe.ReplaceAllString(m[1], ""))
	}
	return p
}

// FetchPuzzle downloads the puzzle page and parses it.
func (c *Client) FetchPuzzle(year, day int) (Puzzle, error) {
	if !Unlocked(year, day) {
		return Puzzle{}, fmt.Errorf("%d day %d unlocks %s", year, day, UnlockTime(year, day).Format(time.RFC1123))
	}
	page, err := c.get(fmt.Sprintf("/%d/day/%d", year, day))
	if err != nil {
		return Puzzle{}, err
	}
	return ParsePuzzle(page), nil
}
