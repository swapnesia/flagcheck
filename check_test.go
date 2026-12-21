package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const fixture = "  -a, --all   All files\n  -v, --verbose    Log\n  -o, --output <file>  Write\n  --[no-]color  Highlight\n  --build  Build\n  --format=FMT  Output format\n  [-g|--global] [--omit <type>]\n"

func TestOffline(t *testing.T) {
	opts := parseHelp(fixture)
	for _, tc := range []struct{ input, status, suggest string }{
		{"tool -av --no-color --global", "ok", ""},
		{"tool --output '-x' --all", "ok", ""},
		{"tool -opath/to/file --format=json", "ok", ""},
		{"tool --omit dev -- --oops", "ok", ""},
		{"tool --biuld", "warning", "--build"},
		{"tool --outpt=secret", "warning", "--output"},
		{"tool -o", "warning", ""},
		{"tool --does-not-exist", "warning", ""},
		{"tool -- -a", "unverified", ""},
		{"tool --all && echo X", "unverified", ""},
		{"tool --all | cat", "unverified", ""},
		{"tool --all >file", "unverified", ""},
		{"tool --all $(echo x)", "unverified", ""},
		{"tool --all $TOKEN", "unverified", ""},
		{"KEY=x tool --all", "unverified", ""},
		{"tool --all 'broken", "unverified", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			r := evaluate(tc.input, opts)
			if r.Status != tc.status || (tc.suggest != "" && r.Issues[0].Suggestion != tc.suggest) || strings.Contains(r.String(), "secret") {
				t.Fatal(r)
			}
		})
	}
}

func TestInstalled(t *testing.T) {
	for _, tc := range []struct{ cmd, status string }{
		{"git commit --amned", "warning"},
		{"git commit -m 'test' --amend", "ok"},
		{"git -C mydir status --short", "ok"},
		{"git status --short -- --not-a-flag", "ok"},
		{"go build -o file -trimpath .", "ok"},
		{"unlisted --foo", "unverified"},
		{"git unknown --foo", "unverified"},
	} {
		if r := evaluate(tc.cmd, nil); r.Status != tc.status {
			t.Errorf("%s: %s", tc.cmd, r)
		}
	}
}

func TestCompose(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("Docker CLI missing")
	}
	if err := exec.Command("docker", "compose", "version").Run(); err != nil {
		t.Skip("Compose missing")
	}
	for _, cmd := range []string{"docker compose up --build -d", "docker compose -f file up --build", "docker run -it alpine sh --private"} {
		if r := evaluate(cmd, nil); r.Status != "ok" {
			t.Errorf("%s: %s", cmd, r)
		}
	}
	r := evaluate("docker compose up --biuld", nil)
	if r.Status != "warning" || r.Issues[0].Suggestion != "--build" {
		t.Fatal(r)
	}
}

func TestNoExecution(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, line := range []string{"git init --quiet", "git status --short; git init", "git status --short $(git init)"} {
		evaluate(line, nil)
	}
	if files, err := os.ReadDir("."); err != nil || len(files) > 0 {
		t.Fatal("working directory changed", files, err)
	}
}

func TestProbeCatalog(t *testing.T) {
	for name, args := range commands {
		if len(args) < 2 || args[0] != strings.Fields(name)[0] || !(args[len(args)-1] == "--help" || args[1] == "-h" || args[len(args)-1] == "-h" || args[1] == "help" || name == "curl") {
			t.Fatal(name, args)
		}
	}
	if r := check(context.Background(), []string{"/tmp/git", "--foo"}, nil); r.Status != "unverified" {
		t.Fatal(r)
	}
}

func TestMCP(t *testing.T) {
	req := strings.Join([]string{
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\"}",
		"{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}",
		"{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{\"name\":\"check_flags\",\"arguments\":{\"command\":\"git commit --amned -m private\"}}}",
	}, "\n")
	var buf bytes.Buffer
	if err := serve(strings.NewReader(req), &buf); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[2], "--amend") || strings.Contains(buf.String(), "private") {
		t.Fatal(buf.String())
	}
	for _, line := range lines {
		if !json.Valid([]byte(line)) {
			t.Fatal(line)
		}
	}
}
