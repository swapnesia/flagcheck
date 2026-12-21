package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

type issue struct {
	Index      int    `json:"index"`
	Flag       string `json:"flag"`
	Reason     string `json:"reason"`
	Suggestion string `json:"suggestion,omitempty"`
}

type result struct {
	Command string  `json:"command,omitempty"`
	Status  string  `json:"status"`
	Checked int     `json:"checked"`
	Issues  []issue `json:"issues,omitempty"`
	Error   string  `json:"error,omitempty"`
}

func unknown(message string) result { return result{Status: "unverified", Error: message} }

func group(path string) bool {
	for name := range commands {
		if strings.HasPrefix(name, path+" ") {
			return true
		}
	}
	return path == "go"
}

var safeName = regexp.MustCompile("^-{1,2}[a-zA-Z0-9?][a-zA-Z0-9_?.-]{0,95}$")

func check(ctx context.Context, args []string, saved options) result {
	if len(args) == 0 || len(args) > 512 {
		return unknown("expected one command with at most 512 arguments")
	}
	path := args[0]
	if saved != nil {
		path = "saved help"
	} else if _, ok := commands[path]; !ok && path != "go" {
		return unknown("unsupported tool; use --help-file for offline checks")
	}
	r := result{Status: "ok"}
	opts := options{}
	loaded := false
	if saved != nil {
		opts = saved
		loaded = true
	}
	for i := 1; i < len(args); i++ {
		raw := args[i]
		if raw == "--" {
			break
		}
		if !strings.HasPrefix(raw, "-") || raw == "-" {
			if saved == nil && group(path) {
				next := path + " " + raw
				if _, ok := commands[next]; !ok {
					return unknown("unsupported subcommand of " + path + "; use --help-file")
				}
				path = next
				loaded = false
				continue
			}
			switch path {
			case "docker run", "docker exec", "docker compose exec", "docker compose run", "docker container run", "docker container exec", "go run", "python", "python3", "node", "uv run", "kubectl exec":
				r.Command = path
				return r.finish()
			}
			continue
		}
		if !loaded {
			local, err := localHelp(ctx, path)
			if err != nil {
				return unknown(err.Error())
			}
			opts = local
			loaded = true
		}
		name, _, attached := strings.Cut(raw, "=")
		if !safeName.MatchString(name) {
			if !strings.HasPrefix(name, "--") && len(name) > 2 && opts[name[:2]] {
				r.Checked++
				continue
			}
			return unknown("unsupported option syntax")
		}
		takes, known := opts[name]
		if !known && !strings.HasPrefix(name, "--") && len(name) > 2 && !strings.HasPrefix(path, "go ") {
			known, takes = cluster(name, opts)
		}
		r.Checked++
		if !known {
			r.Issues = append(r.Issues, issue{i, name, "not listed in help", nearest(name, opts)})
		} else if takes && !attached {
			if i+1 == len(args) {
				r.Issues = append(r.Issues, issue{i, name, "missing value", ""})
			} else {
				i++
			}
		}
	}
	r.Command = path
	return r.finish()
}

func (r result) finish() result {
	if r.Checked == 0 {
		return unknown("no flags to check")
	}
	if len(r.Issues) > 0 {
		r.Status = "warning"
	}
	return r
}

func cluster(s string, opts options) (bool, bool) {
	for i := 1; i < len(s); i++ {
		value, ok := opts["-"+s[i:i+1]]
		if !ok {
			return false, false
		}
		if value {
			return true, i == len(s)-1
		}
	}
	return true, false
}

func nearest(name string, opts options) string {
	if len(name) < 4 {
		return ""
	}
	best, limit := "", min(3, len(name)/4)
	for k := range opts {
		if len(k) > len(name)+limit || len(k) < len(name)-limit {
			continue
		}
		d := distance(name, k)
		if d < limit || (d == limit && (best == "" || k < best)) {
			best, limit = k, d
		}
	}
	return best
}

func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for i := range row {
		row[i] = i
	}
	prev := make([]int, len(row))
	next := make([]int, len(row))
	for i := range a {
		next[0] = i + 1
		for j := range b {
			cost := 0
			if a[i] != b[j] {
				cost = 1
			}
			next[j+1] = min(next[j]+1, row[j+1]+1, row[j]+cost)
			if i > 0 && j > 0 && a[i] == b[j-1] && a[i-1] == b[j] {
				next[j+1] = min(next[j+1], prev[j-1]+1)
			}
		}
		prev, row, next = row, next, prev
	}
	return row[len(b)]
}

func (r result) String() string {
	if r.Error != "" {
		return "unverified: " + r.Error
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s (%d checked)", r.Status, r.Command, r.Checked)
	for _, v := range r.Issues {
		fmt.Fprintf(&b, "\n  %s: %s", v.Flag, v.Reason)
		if v.Suggestion != "" {
			fmt.Fprintf(&b, "; did you mean %s?", v.Suggestion)
		}
	}
	return b.String()
}
