// Package agent runs the Claude Code CLI as the agent seat of a match: it prepares the
// working directory, spawns `claude -p` and streams its output to the match's UI.
package agent

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// Config configures the agent launcher.
type Config struct {
	ClaudeBin string // claude CLI binary (name on PATH or path)
	Model     string // --model; "" means "sonnet"
	Effort    string // --effort; "" means "high" (needed for thinking blocks)
	AgentDir  string // holds strategy.md and lessons.md
	ServerURL string // base URL of this server, e.g. http://127.0.0.1:8080
}

// instructionsFile is the generated rules/strategy/lessons file inside the workdir.
// The CLI does not load it as memory (CLAUDE_CODE_DISABLE_CLAUDE_MDS=1); it is passed via
// --append-system-prompt-file and kept on disk for humans to inspect.
const instructionsFile = "CLAUDE.md"

//go:embed claude.md.tmpl
var claudeTmplSrc string

var claudeTmpl = template.Must(template.New("claude.md").Parse(claudeTmplSrc))

// readOptional returns the trimmed file contents without a leading H1 title, or "" if
// the file does not exist.
func readOptional(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	// Drop a leading "# Title" line: the template supplies its own section heading.
	if strings.HasPrefix(s, "# ") {
		_, rest, _ := strings.Cut(s, "\n")
		s = strings.TrimSpace(rest)
	}
	return s, nil
}

// PrepareWorkdir creates <RunDir>/agent containing only CLAUDE.md (template + strategy +
// lessons) and .mcp.json pointing at ServerURL/mcp/<matchID>. It returns the directory.
func PrepareWorkdir(cfg Config, m *match.Match) (string, error) {
	dir := filepath.Join(m.RunDir, "agent")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	strategy, err := readOptional(filepath.Join(cfg.AgentDir, "strategy.md"))
	if err != nil {
		return "", err
	}
	lessons, err := readOptional(filepath.Join(cfg.AgentDir, "lessons.md"))
	if err != nil {
		return "", err
	}
	if strategy == "" {
		strategy = "(none yet)"
	}
	if lessons == "" {
		lessons = "(none yet)"
	}
	// The rule numbers come from the match's Ruleset, never fixed text (AGT-007).
	rules := m.Rules()
	slotIDs := make([]string, rules.MaxField)
	for i := range slotIDs {
		slotIDs[i] = strconv.Itoa(i)
	}
	var buf bytes.Buffer
	if err := claudeTmpl.Execute(&buf, map[string]any{
		"Seat": int(m.Agent), "Opponent": int(m.Human), "Strategy": strategy, "Lessons": lessons,
		"Keywords": cards.LiveKeywords(), "Factions": engine.Factions, "StartHP": m.MaxHP(),
		"Rules": rules, "SlotIDs": strings.Join(slotIDs, ", "),
		"TurnSeconds": int(m.AgentTurnTimeout() / time.Second),
	}); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, instructionsFile), buf.Bytes(), 0o600); err != nil {
		return "", err
	}
	mcpCfg := map[string]any{"mcpServers": map[string]any{
		"cardfight": map[string]any{
			"type": "http",
			"url":  strings.TrimRight(cfg.ServerURL, "/") + "/mcp/" + m.ID,
			// The match's secret: /mcp/{id} answers 401 without it (SRV-003).
			"headers": map[string]string{"Authorization": "Bearer " + m.MCPToken()},
		},
	}}
	b, err := json.MarshalIndent(mcpCfg, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, ".mcp.json"), b, 0o600); err != nil {
		return "", err
	}
	return dir, nil
}

// BuildArgs returns the claude CLI arguments (flags verified in docs/notes/claude-cli-spike.md).
// The process must run with cmd.Dir = the workdir, since .mcp.json and CLAUDE.md are relative.
func BuildArgs(cfg Config, prompt, resumeSession string) []string {
	model, effort := cfg.Model, cfg.Effort
	if model == "" {
		model = "sonnet"
	}
	if effort == "" {
		effort = "high"
	}
	args := []string{
		"-p", prompt,
		"--output-format", "stream-json", "--verbose",
		"--model", model,
		"--effort", effort,
		"--tools", "",
		"--strict-mcp-config", "--mcp-config", ".mcp.json",
		"--allowedTools", "mcp__cardfight__*",
		"--settings", `{"alwaysThinkingEnabled":true}`,
		"--setting-sources", "project",
		"--append-system-prompt-file", instructionsFile,
	}
	if resumeSession != "" {
		args = append(args, "--resume", resumeSession)
	}
	return args
}
