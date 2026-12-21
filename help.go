package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type options map[string]bool

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*[a-zA-Z]")
var bracketFlags = regexp.MustCompile(`[\[|](-{1,2}[a-zA-Z][-a-zA-Z0-9]*)( <)?`)
var option = regexp.MustCompile("^(-{1,2}[a-zA-Z0-9?][a-zA-Z0-9_?.-]*)(.*)$")
var metavar = regexp.MustCompile("^(<[^>]+>|[A-Z][A-Z0-9_-]*|string[A-Za-z]*|int[0-9]*|uint[0-9]*|duration|float[0-9]*|list|map|path|bytes|number|filter|format|value|file|name|dir|scale|port|address|n)( |$)")

func parseHelp(data string) options {
	flags := options{}
	for _, line := range strings.Split(ansi.ReplaceAllString(data, ""), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[-") {
			for _, m := range bracketFlags.FindAllStringSubmatch(line, -1) {
				flags[m[1]] = m[2] != ""
			}
			continue
		}
		if !strings.HasPrefix(line, "-") {
			continue
		}
		var names []string
		for {
			neg := strings.HasPrefix(line, "--[no-]")
			line = strings.Replace(line, "--[no-]", "--", 1)
			m := option.FindStringSubmatch(line)
			if m == nil {
				break
			}
			name, tail := m[1], m[2]
			if tail != "" && !strings.ContainsRune(" \t,=[|", rune(tail[0])) {
				break
			}
			names = append(names, name)
			if neg {
				flags["--no-"+name[2:]] = false
			}
			rest := strings.TrimLeft(tail, " \t,|")
			if strings.HasPrefix(rest, "--") && (strings.HasPrefix(tail, ",") || strings.HasPrefix(tail, " |") || strings.HasPrefix(tail, " --")) {
				line = rest
				continue
			}
			value := strings.HasPrefix(tail, "=") || (strings.HasPrefix(tail, " ") && metavar.MatchString(tail[1:]))
			for _, n := range names {
				flags[n] = value
			}
			break
		}
	}
	return flags
}

type limitedOutput struct{ bytes.Buffer }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 2<<20 {
		return 0, errors.New("help exceeded 2 MiB")
	}
	return b.Buffer.Write(p)
}

func localHelp(ctx context.Context, path string) (options, error) {
	spec, ok := commands[path]
	if !ok {
		return nil, errors.New("unsupported command")
	}
	exe, err := exec.LookPath(spec[0])
	if err != nil || !filepath.IsAbs(exe) {
		return nil, fmt.Errorf("%s not found on trusted PATH", spec[0])
	}
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(exe), ".exe") {
		return nil, errors.New("expected a native executable")
	}
	dir, err := os.MkdirTemp("", "flagcheck-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(dir)
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, spec[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C", "NO_COLOR=1", "PAGER=cat", "GIT_PAGER=cat", "GH_NO_UPDATE_NOTIFIER=1", "GOTOOLCHAIN=local")
	cmd.WaitDelay = time.Second
	var out limitedOutput
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%s help timed out", path)
	}
	if err != nil && !(spec[0] == "git" && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 129) {
		return nil, fmt.Errorf("%s help failed", path)
	}
	opts := parseHelp(out.String())
	if path == "go build" && strings.Contains(out.String(), "[-o output]") {
		opts["-o"] = true
	}
	if path == "git" {
		usage, _, _ := strings.Cut(out.String(), "\n\n")
		for _, m := range regexp.MustCompile(`[\[| ](-{1,2}[a-zA-Z][-a-zA-Z]*)( <)?`).FindAllStringSubmatch(usage, -1) {
			opts[m[1]] = m[2] != ""
		}
	}
	if len(opts) == 0 {
		return nil, fmt.Errorf("no option definitions in %s help", path)
	}
	if spec[len(spec)-1] == "--help" {
		opts["--help"] = false
	}
	return opts, nil
}
