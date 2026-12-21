package main

import "strings"

var commands = catalog()

func catalog() map[string][]string {
	paths := map[string][]string{
		"curl": {"curl", "--help", "all"},
		"git":  {"git", "-h"},
		"npm":  {"npm", "--help"},
	}
	for _, tool := range strings.Fields("docker kubectl gh rg tar grep ls find sed rsync wget jq node python python3 pip pip3 helm terraform cargo rustc uv codex claude") {
		paths[tool] = []string{tool, "--help"}
	}
	groups := map[string]string{
		"npm":              "install ci run test exec start init publish update uninstall",
		"git":              "add branch checkout cherry-pick clean clone commit config diff fetch grep init log merge mv pull push rebase remote reset restore revert rm show status switch tag worktree",
		"docker":           "build buildx compose container cp create exec image inspect kill logs network ps pull push restart rm rmi run start stats stop system tag volume",
		"docker compose":   "build config cp create down exec images kill logs ls ps pull push restart rm run start stop top up watch",
		"docker buildx":    "build create inspect ls",
		"docker image":     "build ls pull push rm prune tag",
		"docker container": "exec inspect ls logs rm run stop",
		"docker volume":    "create inspect ls prune rm",
		"docker network":   "create inspect ls rm",
		"docker system":    "df info prune",
		"kubectl":          "apply auth config create delete describe diff exec explain get label logs patch port-forward rollout scale set top wait",
		"kubectl rollout":  "history restart status undo",
		"gh":               "api auth issue pr release repo run workflow",
		"gh pr":            "checkout checks create list merge view",
		"gh repo":          "clone create edit fork list view",
		"gh issue":         "create list view",
		"gh release":       "create download list view",
		"gh run":           "list view watch",
		"gh workflow":      "list run view",
		"go":               "build clean fmt generate get install list run test vet",
		"cargo":            "add build check clippy fmt install new run test",
		"uv":               "add build init lock pip run sync venv",
		"uv pip":           "compile install list sync uninstall",
		"pip":              "download freeze install list show uninstall",
		"pip3":             "download freeze install list show uninstall",
		"helm":             "install list template uninstall upgrade",
		"terraform":        "apply destroy fmt init plan validate",
		"codex":            "exec mcp review",
		"claude":           "mcp",
	}
	for root, subs := range groups {
		for _, sub := range strings.Fields(subs) {
			path := root + " " + sub
			args := append(strings.Fields(path), "--help")
			switch root {
			case "git":
				args = []string{"git", sub, "-h"}
			case "go":
				args = []string{"go", "help", sub}
			}
			paths[path] = args
		}
	}
	return paths
}
