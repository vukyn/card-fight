// Command fakeclaude stands in for the claude CLI in launcher and chat tests. It appends
// one JSON line {args, cwd, disable_mds} per run to $FAKECLAUDE_ARGS, prints canned
// stream-json lines (session id from $FAKECLAUDE_SESSION) and exits with
// $FAKECLAUDE_EXIT (default 0). FAKECLAUDE_SESSION=none suppresses the init line;
// $FAKECLAUDE_SLEEP_MS delays the exit. $FAKECLAUDE_GRANDCHILD=<file> first starts
// `sleep 30` sharing this process's stdout and writes its pid to <file>, like a CLI
// wrapper whose child keeps the pipe open (AGT-004). $FAKECLAUDE_TEXT replaces the assistant
// text line ("xin chào").
//
// With `--output-format text` (the chat Claude) it reads the prompt from stdin, records
// it as "stdin" in the args line, sleeps $FAKECLAUDE_SLEEP_MS, then prints
// $FAKECLAUDE_REPLY (default "gg, ván này còn dài") as plain text.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func textMode(args []string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--output-format" && args[i+1] == "text" {
			return true
		}
	}
	return false
}

func main() {
	text := textMode(os.Args[1:])
	rec := map[string]any{
		"args":        os.Args[1:],
		"disable_mds": os.Getenv("CLAUDE_CODE_DISABLE_CLAUDE_MDS"),
	}
	rec["cwd"], _ = os.Getwd()
	if text {
		b, _ := io.ReadAll(os.Stdin)
		rec["stdin"] = string(b)
	}
	if p := os.Getenv("FAKECLAUDE_ARGS"); p != "" {
		b, _ := json.Marshal(rec)
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
	sleep := func() {
		if ms, _ := strconv.Atoi(os.Getenv("FAKECLAUDE_SLEEP_MS")); ms > 0 {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}
	code, _ := strconv.Atoi(os.Getenv("FAKECLAUDE_EXIT"))
	if text {
		sleep()
		reply := os.Getenv("FAKECLAUDE_REPLY")
		if reply == "" {
			reply = "gg, ván này còn dài"
		}
		fmt.Println(reply)
		os.Exit(code)
	}
	if p := os.Getenv("FAKECLAUDE_GRANDCHILD"); p != "" {
		gc := exec.Command("sleep", "30")
		gc.Stdout = os.Stdout // inherits the pipe the launcher reads
		if err := gc.Start(); err == nil {
			os.WriteFile(p, []byte(strconv.Itoa(gc.Process.Pid)), 0o600)
		}
	}
	sid := os.Getenv("FAKECLAUDE_SESSION")
	if sid == "" {
		sid = "sess-fake"
	}
	if sid != "none" { // "none": no init line, so the launcher captures no session id
		fmt.Printf(`{"type":"system","subtype":"init","session_id":%q,"model":"fake-model","tools":["mcp__cardfight__play"]}`+"\n", sid)
	}
	line := os.Getenv("FAKECLAUDE_TEXT") // the assistant text line; default "xin chào"
	if line == "" {
		line = "xin chào"
	}
	tb, _ := json.Marshal(line)
	fmt.Printf(`{"type":"assistant","message":{"content":[{"type":"text","text":%s}]},"session_id":%q}`+"\n", tb, sid)
	fmt.Fprintln(os.Stderr, "fake stderr line")
	sleep()
	os.Exit(code)
}
