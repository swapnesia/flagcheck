package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
)

var version = "dev"

func evaluate(line string, saved options) result {
	args, err := split(line)
	if err != nil {
		return unknown(err.Error())
	}
	return check(context.Background(), args, saved)
}

func main() {
	if b, ok := debug.ReadBuildInfo(); ok && version == "dev" && b.Main.Version != "" && b.Main.Version != "(devel)" {
		version = b.Main.Version
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" {
		if err := serve(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	jsonOut := flag.Bool("json", false, "emit JSON")
	saved := flag.String("help-file", "", "use a saved help file instead of running a local tool")
	list := flag.Bool("list", false, "list supported command paths")
	ver := flag.Bool("version", false, "print version")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "flagcheck [options] 'docker compose up --biuld'\nflagcheck [options] -- git commit --amned\nflagcheck mcp")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *ver {
		fmt.Println("flagcheck", version)
		return
	}
	if *list {
		var paths []string
		for path := range commands {
			paths = append(paths, path)
		}
		slices.Sort(paths)
		for _, p := range paths {
			fmt.Println(p)
		}
		return
	}
	var opts options
	var r result
	if *saved != "" {
		f, err := os.Open(*saved)
		if err != nil {
			r = unknown("cannot open help file")
		} else {
			data, err := io.ReadAll(io.LimitReader(f, 2<<20+1))
			f.Close()
			opts = parseHelp(string(data))
			if err != nil || len(data) > 2<<20 || len(opts) == 0 {
				r = unknown("invalid or empty help file (limit 2 MiB)")
			}
		}
	}
	if r.Error == "" {
		switch {
		case flag.NArg() == 0:
			flag.Usage()
			os.Exit(2)
		case flag.NArg() == 1 && flag.Arg(0) == "-":
			data, err := io.ReadAll(io.LimitReader(os.Stdin, 65537))
			if err != nil {
				r = unknown("cannot read stdin")
			} else {
				r = evaluate(string(data), opts)
			}
		case flag.NArg() == 1:
			r = evaluate(flag.Arg(0), opts)
		default:
			r = check(context.Background(), flag.Args(), opts)
		}
	}
	if *jsonOut {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			os.Exit(2)
		}
	} else {
		fmt.Println(r)
	}
	switch r.Status {
	case "warning":
		os.Exit(1)
	case "unverified":
		os.Exit(2)
	}
}
