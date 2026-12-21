package main

import (
	"bufio"
	"encoding/json"
	"io"
)

type object = map[string]any

func serve(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		var req struct {
			ID      json.RawMessage
			JSONRPC string
			Method  string
			Params  struct {
				Name      string
				Arguments struct{ Command string }
			}
		}
		reply := object{"jsonrpc": "2.0"}
		fail := func(code int, msg string) { reply["error"] = object{"code": code, "message": msg} }
		if !json.Valid(scanner.Bytes()) {
			fail(-32700, "Parse error")
		} else if json.Unmarshal(scanner.Bytes(), &req) != nil || req.JSONRPC != "2.0" || req.Method == "" {
			fail(-32600, "Invalid request")
		} else if req.ID == nil {
			continue
		} else {
			switch req.Method {
			case "initialize":
				reply["result"] = object{"protocolVersion": "2025-06-18", "capabilities": object{"tools": object{}}, "serverInfo": object{"name": "flagcheck", "version": version}}
			case "ping":
				reply["result"] = object{}
			case "tools/list":
				tool := object{"name": "check_flags", "description": "Check one literal CLI command against installed help. Never supply credentials. This does not approve a command for execution.", "inputSchema": object{"type": "object", "properties": object{"command": object{"type": "string", "maxLength": 65536}}, "required": []string{"command"}}}
				reply["result"] = object{"tools": []object{tool}}
			case "tools/call":
				if req.Params.Name != "check_flags" || req.Params.Arguments.Command == "" {
					fail(-32602, "Expected check_flags with a command")
					break
				}
				r := evaluate(req.Params.Arguments.Command, nil)
				reply["result"] = object{"content": []object{{"type": "text", "text": r.String()}}, "isError": r.Status == "unverified"}
			default:
				fail(-32601, "Method not found")
			}
		}
		reply["id"] = req.ID
		if err := enc.Encode(reply); err != nil {
			return err
		}
	}
	return scanner.Err()
}
