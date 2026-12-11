// Package mcpserver exposes one match to the agent (seat m.Agent) as MCP tools over
// streamable HTTP. It is named mcpserver to avoid clashing with go-sdk's mcp package.
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// Lessons stores the agent's cross-game notes, one text per scope (AGT-019): scope is a
// file stem from match.LessonScopes.Files ("general", "as-<deck>", "vs-<faction>").
type Lessons interface {
	Read(scope string) (string, error)
	Write(matchID, scope, text string) error
	// Files lists the lesson files and the game log with their word counts (AGT-020).
	Files() ([]match.LessonFile, error)
}

// maxWait is how long wait_for_my_turn blocks; newServer takes it as a parameter, so a test
// shortens its own server's wait without touching shared state.
const maxWait = 45 * time.Second

const (
	// maxLessonsBytes caps each scope's raw text too: the word limit alone admits huge words.
	// The word caps are match.GeneralLessonsWords and match.ScopedLessonsWords (AGT-019).
	maxLessonsBytes = 16 << 10
	// An old file under a third of its cap is too short to guard (AGT-018).
	// minKeptLessonsPercent: a new set must keep at least this share of the old word count, so a
	// review that overran the cap cannot pass by dropping every old lesson (AGT-018).
	minKeptLessonsPercent = 60
	pathPrefix            = "/mcp/"
)

// Handler serves /mcp/{matchID}. Unknown match -> 404.
//
// It runs the streamable-HTTP transport in stateless mode: every tool call is
// self-contained (the match holds all state), so no MCP session bookkeeping is needed
// and the agent CLI can reconnect freely. A fresh mcp.Server is built per request.
func Handler(lookup func(matchID string) *match.Match, lessons Lessons) http.Handler {
	inner := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		m := lookup(matchID(r))
		if m == nil {
			return nil
		}
		return newServer(m, lessons, maxWait)
	}, &mcp.StreamableHTTPOptions{Stateless: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := matchID(r)
		m := lookup(id)
		if id == "" || m == nil {
			http.NotFound(w, r)
			return
		}
		// Each match has its own bearer token, written only into its agent's .mcp.json;
		// loopback and the Host allowlist alone let any local process play the agent seat.
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !m.CheckMCPToken(tok) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="cardfight"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		inner.ServeHTTP(w, r)
	})
}

func matchID(r *http.Request) string {
	id := strings.TrimPrefix(r.URL.Path, pathPrefix)
	return strings.Trim(id, "/")
}

type noInput struct{}

type playInput struct {
	ActionID string `json:"action_id" jsonschema:"id of a legal action, e.g. summon:0:1:attack (hand card 0 into field slot 1, which is empty or freed by a sacrifice), cast:<hand> (cast a spell card from your hand), cast:<hand>:<slot> (cast an equip spell onto your monster in that slot), set:<hand> (set a trap card face down in your lowest free Spell/Trap slot), choose:trap:<slot> / choose:hand:<idx> / choose:skip (answer a trap window: an attack on you, or the opponent's normal summon; or a chain or third-summon window, where choose:hand:<idx> answers with a From-hand card) or end_turn"`
	Reason   string `json:"reason" jsonschema:"one sentence explaining why you chose this action"`
	// Card guards a hand action (AGT-011): when set and the action has a hand index, play is
	// refused unless that hand card has this id.
	Card string `json:"card,omitempty" jsonschema:"id of the hand card this action uses (summon, cast, set, discard); play is refused if that hand index holds another card"`
}

type historyInput struct {
	SinceTurn int `json:"since_turn" jsonschema:"return events from this turn onward (0 for all)"`
}

// lessonsInput holds one list of line edits per lesson file (AGT-024): the agent edits its
// lessons line by line and never resubmits a whole file, so an old lesson leaves only through an
// explicit delete with a reason.
type lessonsInput struct {
	General   []lessonEdit `json:"general,omitempty" jsonschema:"edits to the general lessons (rules, action syntax, habits for every game; no line may start with a game label gNN), file at most 1500 words; empty keeps the file"`
	AsDeck    []lessonEdit `json:"as_deck,omitempty" jsonschema:"edits to the lessons on playing the deck you held this game, file at most 800 words; empty keeps the file"`
	VsFaction []lessonEdit `json:"vs_faction,omitempty" jsonschema:"edits to the lessons on the opponent's faction and how to beat it, file at most 800 words; empty keeps the file"`
}

// lessonsField is one submit_lessons field bound to its scope file; text is the file after the
// edits, filled by the handler.
type lessonsField struct {
	name, scope string
	edits       []lessonEdit
	cap         int
	text        string
	counts      lessonEditCounts
}

// lessonsFields binds the submitted edits to the match's scope files; a non-empty field
// whose scope the match lacks is an error.
func lessonsFields(m *match.Match, in lessonsInput) ([]lessonsField, string) {
	gen, as, vs := m.LessonScopes().Files()
	all := []lessonsField{
		{name: "general", scope: gen, edits: in.General, cap: match.GeneralLessonsWords},
		{name: "as_deck", scope: as, edits: in.AsDeck, cap: match.ScopedLessonsWords},
		{name: "vs_faction", scope: vs, edits: in.VsFaction, cap: match.ScopedLessonsWords},
	}
	var out []lessonsField
	for _, f := range all {
		if len(f.edits) == 0 {
			continue
		}
		if f.scope == "" {
			return nil, fmt.Sprintf("%s: this match has no such lessons file; leave it empty", f.name)
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, "nothing to save: fill general, as_deck and/or vs_faction"
	}
	return out, ""
}

// agentAction is a legal action as the agent sees it: an action with a hand index also names
// that hand card (AGT-011), so a stale index is visible in the list the agent picks from.
type agentAction struct {
	engine.Action
	Card string `json:"card,omitempty"`
	Name string `json:"name,omitempty"`
}

// withCards decorates legal with the hand card of every action that has a hand index in range.
func withCards(v engine.PlayerView, legal []engine.Action) []agentAction {
	out := make([]agentAction, 0, len(legal))
	for _, a := range legal {
		x := agentAction{Action: a}
		if a.HandIdx >= 0 && a.HandIdx < len(v.Me.Hand) {
			x.Card, x.Name = v.Me.Hand[a.HandIdx].ID, v.Me.Hand[a.HandIdx].Name
		}
		out = append(out, x)
	}
	// RUL-023: concede is offered while the seat has something to do and may concede; it is
	// never in the engine's LegalActions, so the UI menus and the timeout auto-plays skip it.
	if len(legal) > 0 && v.CanConcede {
		out = append(out, agentAction{Action: engine.ConcedeAction()})
	}
	return out
}

// cardMismatch reports why play must refuse actionID for a card guard, or "" when it may go on:
// no guard, an unknown action, an action with no hand index, or the right card at that index.
func cardMismatch(v engine.PlayerView, legal []engine.Action, actionID, card string) string {
	if card == "" {
		return ""
	}
	for _, a := range legal {
		if a.ID != actionID || a.HandIdx < 0 || a.HandIdx >= len(v.Me.Hand) {
			continue
		}
		held := v.Me.Hand[a.HandIdx].ID
		if held == card {
			return ""
		}
		var mine []string
		for _, b := range legal {
			if b.HandIdx >= 0 && b.HandIdx < len(v.Me.Hand) && v.Me.Hand[b.HandIdx].ID == card {
				mine = append(mine, b.ID)
			}
		}
		return fmt.Sprintf("hand card %d is %s, not %s. Actions for %s: %s", a.HandIdx, held, card, card, strings.Join(mine, ","))
	}
	return ""
}

// cardMismatchError refuses a play whose card guard does not match. The card details come after
// " Legal:", which the agent panel cuts off (errorSummary): the human never reads the agent's
// hand cards (AGT-010 review C1).
type cardMismatchError struct {
	action, legal, detail string
}

func (e *cardMismatchError) Error() string {
	return "card does not match the hand card of " + e.action + ". Legal: " + e.legal + ". " + e.detail
}

// Output shapes (all returned as JSON text content). Decision is the open decision when
// the agent must answer it; view.decision shows any open decision, since they are public.
type turnOut struct {
	Status    string            `json:"status"`
	View      engine.PlayerView `json:"view"`
	Legal     []agentAction     `json:"legal"`
	Decision  *engine.Decision  `json:"decision,omitempty"`
	NewEvents []match.Entry     `json:"new_events"`
}

type stateOut struct {
	View     engine.PlayerView `json:"view"`
	Legal    []agentAction     `json:"legal"`
	Decision *engine.Decision  `json:"decision,omitempty"`
}

type legalOut struct {
	Legal    []agentAction    `json:"legal"`
	Decision *engine.Decision `json:"decision,omitempty"`
}

type playOut struct {
	NewEvents []match.Entry `json:"new_events"`
	Over      bool          `json:"over"`
	Legal     []agentAction `json:"legal"`
	// Decision and Hint are set only while the opponent is answering a decision.
	Decision *engine.Decision `json:"decision,omitempty"`
	Hint     string           `json:"hint,omitempty"`
}

func textResult(v any) *mcp.CallToolResult {
	b, err := json.Marshal(v)
	if err != nil {
		return errResult(err.Error())
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}
}

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

func ids(as []engine.Action) string {
	s := make([]string, len(as))
	for i, a := range as {
		s[i] = a.ID
	}
	return strings.Join(s, ",")
}

// myDecision returns the open decision in v when seat me decides it, else nil. v must
// already be stripped of printings.
func myDecision(v engine.PlayerView, me engine.PlayerID) *engine.Decision {
	if v.Decision != nil && v.Decision.Decider == me {
		return v.Decision
	}
	return nil
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func newServer(m *match.Match, lessons Lessons, wait time.Duration) *mcp.Server {
	me := m.Agent
	s := mcp.NewServer(&mcp.Implementation{Name: "cardfight", Version: "1.0.0"}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wait_for_my_turn",
		Description: "Block (up to 45s) until you must act (your turn, a decision you must answer, even on the opponent's turn, or your opening redraw / keep answer) or the game ends. Returns status (your_turn | still_waiting | game_over), your view, legal actions, the decision you must answer if any, and new events. If still_waiting, call it again.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		ti, err := m.WaitForTurn(ctx, me, wait)
		if err != nil {
			return errResult("wait cancelled: " + err.Error()), nil, nil
		}
		v := engine.StripPrinting(ti.View)
		return textResult(turnOut{Status: ti.Status, View: v, Legal: withCards(v, ti.Legal), Decision: myDecision(v, me), NewEvents: nonNil(match.StripPrintingEntries(ti.NewEvents))}), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_state",
		Description: "Your current view of the game and your legal actions. Each field always has one entry per slot; an empty slot is null and the entry index is the slot id.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		v, legal := m.View(me)
		v = engine.StripPrinting(v)
		return textResult(stateOut{View: v, Legal: withCards(v, legal), Decision: myDecision(v, me)}), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "legal_actions",
		Description: "Your legal actions (empty when you need not act or the game is over), plus the decision you must answer, if any.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		v, legal := m.View(me)
		return textResult(legalOut{Legal: withCards(v, legal), Decision: myDecision(engine.StripPrinting(v), me)}), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "play",
		Description: "Play one legal action by id. A summon names its field slot (empty, or freed by its sacrifices): summon:<hand>:<slot>:<attack|defense>; a card with a sacrifice cost adds the slots to sacrifice (action.sacrifice): summon:<hand>:<slot>:<stance>:<s1>,<s2>. A card whose cost has presence can be summoned only while a monster with that name (name = exact, contains = substring) is on your own field; legal already reflects it. A spell card in your hand is cast with cast:<hand> (your Main 1 or Main 2, no decision open; it costs no summon; an instant goes to the graveyard after it resolves). An equip spell is cast with cast:<hand>:<slot> onto one of your own monsters (Golden Headband: onto one of the opponent's monsters; it stays in your zone, view equip_opp) and an environment spell with cast:<hand>; both stay on the field (view spells / env; their ATK bonus shows in atk_aura) and an equip leaves with its monster. A trap card in your hand is set face down with set:<hand> (your Main 1 or Main 2, no decision open, a Spell/Trap slot free; it costs no summon); the opponent sees only a face-down card, and a trap cannot fire in the turn it was set. When the opponent declares an attack and one of your set traps can fire, you get a private decision on their turn (window trap): choose:trap:<slot> fires that trap, choose:skip declines; one trap per attack. A two-trigger trap (Guardian Veil, Warding Charm) can fire from either window, an attack on you or an opponent's effect, and its ward lasts until the end of that turn. When you attack and the opponent stops to decide, that is its trap window: call wait_for_my_turn. The same window (trigger ally_battle_destroyed) opens when one of your own monsters is destroyed in battle, also in your own turn when your attacker loses: choose:trap:<slot> or choose:skip. A chain: when the opponent activates an effect (a monster's effect, a spell, a trap) and one of your set traps or From-hand cards can answer it, you get the same kind of private decision (window chain): choose:trap:<slot> adds that trap as the next link, choose:hand:<idx> discards that hand card to add its effect as the next link (once per turn), choose:skip lets the link resolve; links resolve last in, first out, and a negated link keeps its cost. A summon trap (Brick Wall) first asks its owner a private source decision (window summon_source): choose:hand or choose:deck, then the placement steps. When you activate an effect and the opponent stops to decide, that is its chain window: call wait_for_my_turn. A decision is answered with choose:<option id>. In phase setup the coin-toss winner plays order:first or order:second (go first or second); nothing else is legal then. After the order and the deal, both players answer the opening at the same time, still in phase setup (view.opening): redraw (your whole hand goes back into your deck, it is shuffled and you draw the same number of cards) or keep; the opponent learns only that you answered until both have, then a redraw event shows who redrew. A per_turn monster on your field activates with activate:field:<slot>, and a from_graveyard card in your graveyard with activate:grave:<idx> (the card stays there); each once per turn, in your Main 1 or Main 2, costing no summon. Each card's effects list names its keywords (a card may have several); a card with a taunt field is a taunt monster (while the opponent has one on the field, only taunt monsters can be attacked, and legal lists only those targets); a card with undying (Undying) survives N battle destroys per turn (unit.undying_used counts them; a protect event marks one), and a card with recall (Recall) returns to its owner's hand after its attack resolves (a return event); a monster's effective ATK is card.atk + atk_bonus + atk_aura, 0 to 99 (a kill-trigger monster grows by destroying defenders; atk_aura is an On Field (on_field) monster's live bonus, including those from your other monsters' on_field effects; a monster with extra_attacks > 0 may attack again, and the battle-only ATK/DEF change of an On Attack effect shows as mod on the effect event with detail attack that follows the attack event). concede (listed in legal whenever you may act, any phase) ends the game at once as your loss: play it only when the loss is certain. A non-empty one-sentence reason is required. Returns the resulting events.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in playInput) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Reason) == "" {
			_, legal := m.View(me)
			return errResult("reason is required. Legal: " + ids(legal)), nil, nil
		}
		var es []match.Entry
		var err error
		if in.Card == "" {
			es, err = m.Play(me, in.ActionID, in.Reason)
		} else {
			// The guard runs under the match lock at apply time, so the hand cannot move between
			// the check and the play (AGT-012).
			es, err = m.PlayGuarded(me, in.ActionID, in.Reason, func(before engine.PlayerView, legal []engine.Action) error {
				if why := cardMismatch(before, legal, in.ActionID, in.Card); why != "" {
					return &cardMismatchError{action: in.ActionID, legal: ids(legal), detail: why}
				}
				return nil
			})
		}
		var mismatch *cardMismatchError
		if errors.As(err, &mismatch) {
			return errResult(mismatch.Error()), nil, nil
		}
		v, legal := m.View(me)
		opponentDeciding := v.Decision != nil && v.Decision.Decider != me && !v.Over
		if err != nil && es == nil {
			if opponentDeciding {
				return errResult(err.Error() + ". Your opponent is answering a decision; call wait_for_my_turn"), nil, nil
			}
			return errResult(err.Error() + ". Legal: " + ids(legal)), nil, nil
		}
		if err != nil { // action applied but log write failed; still report it
			return errResult(err.Error()), nil, nil
		}
		out := playOut{NewEvents: nonNil(viewEntries(m, es)), Over: v.Over, Legal: withCards(v, legal)}
		if opponentDeciding {
			out.Decision = engine.StripPrinting(v).Decision
			out.Hint = "Your opponent is answering a decision; call wait_for_my_turn."
		}
		return textResult(out), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_history",
		Description: "Events (with reasons) from turn since_turn onward, as you may see them.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in historyInput) (*mcp.CallToolResult, any, error) {
		return textResult(nonNil(match.StripPrintingEntries(m.History(me, in.SinceTurn)))), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "submit_lessons",
		Description: "After the game is over, save lessons learned for future games: each field is a list of line edits to one lesson file (op add / replace / delete, line = the number the review prompt shows; delete needs a why). Lines you do not name stay word for word. Files: general (max 1500 words), as_deck and vs_faction (max 800 words each); an empty field keeps the file. A file is saved once per match: after a refusal, resend every field that was not saved, fixed.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in lessonsInput) (*mcp.CallToolResult, any, error) {
		if v, _ := m.View(me); !v.Over {
			return errResult("game is not over yet"), nil, nil
		}
		if lessons == nil {
			return errResult("lessons not configured"), nil, nil
		}
		fields, msg := lessonsFields(m, in)
		if msg != "" {
			return errResult(msg), nil, nil
		}
		// Edits name the line numbers of the files as the review prompt showed them; once a file
		// is saved its numbers no longer hold, so it takes no more edits this match (AGT-024).
		// A file not saved yet still matches the prompt, so a later call may save it (AGT-025).
		for _, f := range fields {
			if m.LessonScopeSaved(f.scope) {
				return errResult(fmt.Sprintf("%s already saved for this match; leave it empty and resend only the fields not saved yet", f.name)), nil, nil
			}
		}
		// Every field is checked before any file is written.
		for i := range fields {
			f := &fields[i]
			old, err := lessons.Read(f.scope)
			if err != nil {
				return errResult(fmt.Sprintf("%s: cannot read the old lessons: %v", f.name, err)), nil, nil
			}
			text, counts, err := applyLessonEdits(f.name, old, f.edits)
			if err != nil {
				return errResult(err.Error()), nil, nil
			}
			f.text, f.counts = text, counts
			if n := len(f.text); n > maxLessonsBytes {
				return errResult(fmt.Sprintf("%s too long: %d bytes (max %d)", f.name, n, maxLessonsBytes)), nil, nil
			}
			if n := len(strings.Fields(f.text)); n > f.cap {
				return errResult(fmt.Sprintf("%s too long: %d words after the edits (max %d, %d over). Nothing was saved. Resend %s with your new edits PLUS replace edits that shorten old lines by at least %d words (delete, with a why, only the weakest or outdated ones); never drop the field or all the old lessons.", f.name, n, f.cap, n-f.cap, f.name, n-f.cap)), nil, nil
			}
			if msg := lessonsShrinkRefusal(old, *f); msg != "" {
				return errResult(msg), nil, nil
			}
		}
		var done []string
		for _, f := range fields {
			if err := lessons.Write(m.ID, f.scope, f.text); err != nil {
				return errResult(err.Error()), nil, nil
			}
			m.MarkLessonScopeSaved(f.scope)
			done = append(done, f.name+": "+f.counts.String())
		}
		m.MarkLessonsSaved() // a review that ends without this can be restarted (AGT-005)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "saved (" + strings.Join(done, "; ") + ")"}}}, nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_lessons",
		Description: "Look up your lessons from earlier games, any time (read-only): no query lists the files (general, as-<deck>, vs-<faction>, games = one line per game played); a file name returns it; any other word returns the matching lines. Use it for a card, faction or deck you do not know well.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchLessonsInput) (*mcp.CallToolResult, any, error) {
		if lessons == nil {
			return errResult("lessons not configured"), nil, nil
		}
		text, err := searchLessons(lessons, in.Query)
		if err != nil {
			return errResult(err.Error()), nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "my_decklist",
		Description: "Your own deck, any time (read-only): `start` = every card your deck held as the match started, `in_deck` = the cards still in your deck now, as counts per card sorted by name (never the order, which is random and hidden). Use it to plan what you can still draw or search; never name a card you have not played.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
		return textResult(myDecklist(m)), nil, nil
	})

	return s
}

// viewEntries hides what the agent may not see (such as the human's drawn card and
// every printing) in entries returned by Play, which are unfiltered.
func viewEntries(m *match.Match, es []match.Entry) []match.Entry {
	evts := make([]engine.Event, len(es))
	for i, e := range es {
		evts[i] = e.Event
	}
	vs := engine.ViewEvents(evts, m.Agent)
	out := make([]match.Entry, len(es))
	for i := range es {
		out[i] = match.Entry{Event: vs[i], Reason: es[i].Reason}
	}
	return match.StripPrintingEntries(out)
}

// lessonsShrinkRefusal refuses a new text for one scope file that keeps less than
// minKeptLessonsPercent of that file's old word count, once the old text holds at least a third
// of the file's cap (AGT-018, per file since AGT-019). Since AGT-024 the text comes from line
// edits, so only a run of deletes can trip it. The old count is clamped to the cap.
func lessonsShrinkRefusal(old string, f lessonsField) string {
	oldWords := len(strings.Fields(old))
	if oldWords < f.cap/3 {
		return ""
	}
	// An old file over the cap (edited by hand) must not push the floor past the cap.
	oldWords = min(oldWords, f.cap)
	n := len(strings.Fields(f.text))
	if n*100 >= oldWords*minKeptLessonsPercent {
		return ""
	}
	return fmt.Sprintf("%s refused: the edits leave %d words of %d words of existing lessons. Delete only lessons that no longer hold and compress with replace; keep at least %d words and at most %d.",
		f.name, n, oldWords, (oldWords*minKeptLessonsPercent+99)/100, f.cap)
}
