package main

import (
	"errors"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var unsupported = errors.New("expected one literal command without shell operators, substitutions or assignments")

func split(line string) ([]string, error) {
	if len(line) > 65536 || strings.ContainsAny(line, "\x00\x1b") {
		return nil, unsupported
	}
	f, err := syntax.NewParser().Parse(strings.NewReader(line), "")
	if err != nil || len(f.Stmts) != 1 {
		return nil, unsupported
	}
	st := f.Stmts[0]
	call, ok := st.Cmd.(*syntax.CallExpr)
	if !ok || st.Negated || st.Background || st.Coprocess || len(st.Redirs) > 0 || len(call.Assigns) > 0 || len(call.Args) == 0 || len(call.Args) > 512 {
		return nil, unsupported
	}
	args := make([]string, len(call.Args))
	for i, w := range call.Args {
		var b strings.Builder
		for _, p := range w.Parts {
			switch x := p.(type) {
			case *syntax.Lit:
				b.WriteString(unescape(x.Value, false))
			case *syntax.SglQuoted:
				if x.Dollar {
					return nil, unsupported
				}
				b.WriteString(x.Value)
			case *syntax.DblQuoted:
				if x.Dollar {
					return nil, unsupported
				}
				for _, part := range x.Parts {
					v, ok := part.(*syntax.Lit)
					if !ok {
						return nil, unsupported
					}
					b.WriteString(unescape(v.Value, true))
				}
			default:
				return nil, unsupported
			}
		}
		args[i] = b.String()
	}
	return args, nil
}

func unescape(s string, quoted bool) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && (!quoted || strings.ContainsRune("\\\"$\x60\n", rune(s[i+1]))) {
			i++
			if s[i] == '\n' {
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}
