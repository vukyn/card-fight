# Card Fight v2 — Agent Arena Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Viết lại `card-fight` thành game đấu bài trên trình duyệt, người chơi đấu real time với một phiên Claude Code CLI chơi qua MCP, suy nghĩ của agent hiện trên panel.

**Architecture:** `internal/engine` là luật thuần (không I/O). `internal/match` giữ 1 ván, 2 seat, phát update. `internal/server` (HTTP + WebSocket + file tĩnh) phục vụ người; `internal/mcp` phục vụ agent; `internal/agent` spawn `claude -p --output-format stream-json` và đẩy stream lên match. Bài/deck nạp từ YAML (`internal/cards`).

**Tech Stack:** Go 1.24+ (máy có go1.27.3), `gopkg.in/yaml.v3` v3.0.1, `github.com/coder/websocket` v1.8.15, `github.com/modelcontextprotocol/go-sdk` v1.8.0, Claude Code CLI 2.1.x, HTML/JS/CSS vanilla (không build step).

**Spec:** `docs/superpowers/specs/2026-11-18-agent-arena-design.md`

## Global Constraints

- Branch `v2-agent-arena`. Module name giữ `card-fight`.
- Luật: HP 30, rút đầu 3, field tối đa 3, deck đúng 30 lá, ATK/DEF 0–99; người đi trước không rút lượt 1; lá vừa summon không đổi stance và không tấn công trong lượt đó; không battle ở lượt 1 của ván; `end_turn` hợp lệ bất cứ lúc nào.
- Engine từ chối mọi action không nằm trong `LegalActions`.
- Không kênh nào hướng tới agent (MCP tool output, error message, CLAUDE.md, workdir của agent) được chứa tên bài trên tay người hay thứ tự deck của bất kỳ ai.
- Agent chạy với `--tools ""` (không có tool built-in) và chỉ MCP `cardfight`.
- Không dùng API key; dùng `claude` đã đăng nhập subscription. Không dùng `--bare` (chỉ chạy với API key).
- Mặc định model `sonnet`, đổi được qua flag.
- Lessons: tối đa 1500 từ; mỗi lần ghi đè, bản cũ lưu `agent/lessons.history/<match-id>.md`.
- Chạy được trên Windows (đường dẫn dùng `filepath`, spawn qua `exec.Command`).
- `runs/` nằm trong `.gitignore`.

## Review Focus

1. Người bấm 2 lần nhanh hoặc gửi action ID cũ sau khi state đổi → lần sau bị từ chối `ErrIllegalAction`, state chỉ đổi 1 lần, UI nhận lại state mới. (Task 7, Task 8)
2. Agent gọi `play` khi không phải lượt mình hoặc sau khi ván kết thúc → lỗi kèm danh sách action hợp lệ (rỗng nếu hết ván), state không đổi. (Task 9)
3. Reload trình duyệt giữa ván → client nhận lại đủ state, log ván và backlog stream của agent. (Task 8)
4. Process `claude` thoát giữa ván (crash, hết quota) → UI hiện trạng thái agent `stopped` kèm exit code; nút restart chạy lại bằng `--resume <session_id>` và agent chơi tiếp. (Task 10)
5. Rò rỉ thông tin ẩn qua `wait_for_my_turn`, `get_state`, `get_history`, lỗi của `play` → test so JSON đầu ra với tên các lá trên tay người: không được xuất hiện. (Task 5, Task 9)

---

### Task 1: Spike Claude CLI (bỏ đi sau khi xong)

Xác nhận cờ CLI trước khi viết `internal/agent`. Không có test; đầu ra là file ghi chú + fixture.

**Files:**
- Create: `docs/notes/claude-cli-spike.md`
- Create: `internal/agent/testdata/stream-sample.jsonl`
- Scratch (không commit): một MCP server Go tối thiểu có tool `ping` trả `"pong"`

- [ ] **Step 1:** Viết MCP server tạm (go-sdk v1.8.0, streamable HTTP trên `127.0.0.1:8765/mcp`) có tool `ping`. Viết `.mcp.json`:
```json
{"mcpServers":{"cardfight":{"type":"http","url":"http://127.0.0.1:8765/mcp"}}}
```
- [ ] **Step 2:** Chạy trong thư mục tạm chứa `.mcp.json` và một `CLAUDE.md` một dòng ("Luôn gọi tool ping trước khi trả lời"):
```
claude -p "Gọi ping rồi nói kết quả" --output-format stream-json --verbose --model sonnet --tools "" --strict-mcp-config --mcp-config .mcp.json --allowedTools "mcp__cardfight__*" --settings "{\"alwaysThinkingEnabled\":true}" --setting-sources project
```
- [ ] **Step 3:** Ghi vào `docs/notes/claude-cli-spike.md`, mỗi mục trả lời có/không + bằng chứng:
  - có dòng `type:"assistant"` chứa content block `thinking` không (nếu không: thử `--effort high`, ghi lại cách nào bật được);
  - `CLAUDE.md` trong cwd có được nạp không khi `--setting-sources project`; hook/CLAUDE.md của user (`~/.claude`) có lọt vào phiên không (tìm dấu hiệu caveman/RTK trong output);
  - tool `mcp__cardfight__ping` có được gọi mà không hỏi quyền;
  - `session_id` nằm ở dòng nào (`type:"system"`, `subtype:"init"`);
  - `claude -p "..." --resume <session_id> ...` có chạy tiếp được;
  - MCP tool block 60s (`time.Sleep`) có bị timeout không; biến môi trường `MCP_TOOL_TIMEOUT` có tác dụng không.
- [ ] **Step 4:** Lưu toàn bộ stdout của Step 2 vào `internal/agent/testdata/stream-sample.jsonl` (fixture cho Task 10). Nếu cờ nào ở Step 2 sai, sửa Global Constraints/Task 10 của plan này theo kết quả và ghi rõ trong note.
- [ ] **Step 5:** Commit
```bash
git add docs/notes/claude-cli-spike.md internal/agent/testdata/stream-sample.jsonl
git commit -m "docs: record claude CLI spike findings"
```

---

### Task 2: Dọn code cũ, dựng khung module, TODO.md

**Files:**
- Delete: `main.go`, `internal/core/`, `internal/data/`, `internal/game/`, `internal/network/`, `todo`, `.vscode/launch.json`
- Modify: `go.mod` (go version theo yêu cầu của go-sdk), `.gitignore` (thêm `runs/`, `agent/lessons.history/`), `Makefile` (`run: go run ./cmd/arena`, `test: go test ./...`)
- Create: `cmd/arena/main.go` (tạm: in "arena" rồi thoát), `TODO.md`

- [ ] **Step 1:** Xóa file cũ; tạo `cmd/arena/main.go`; `go get gopkg.in/yaml.v3@v3.0.1 github.com/coder/websocket@v1.8.15 github.com/modelcontextprotocol/go-sdk@v1.8.0`.
- [ ] **Step 2:** Viết `TODO.md` theo skill `writing-todo`, với các mục open từ spec §10: chọn ngôn ngữ script hiệu ứng (YAML khai báo / Lua `gopher-lua` / Starlark; nghiêng YAML trước + Lua lối thoát), hiệu ứng lá bài + Spell/Trap, giới hạn tay 5, mở rộng luật dần, tool `cards.cdb` → YAML, UI React, replay từ `log.jsonl`.
- [ ] **Step 3:** Run `go build ./... && go vet ./...` → không lỗi.
- [ ] **Step 4:** Commit `chore: remove v1 code, scaffold v2 layout and TODO`.

---

### Task 3: Engine — kiểu dữ liệu, khởi tạo ván

**Files:**
- Create: `internal/engine/types.go`, `internal/engine/game.go`
- Test: `internal/engine/game_test.go`, helper `internal/engine/testhelp_test.go`

**Interfaces — Produces:**
```go
type PlayerID int            // 0 hoặc 1
type Stance string           // StanceAttack="attack", StanceDefense="defense"
type Card struct { ID, Name string; ATK, DEF int }          // json tags snake_case
type Ruleset struct {
    StartHP, StartHand, MaxField, DeckSize int
    FirstPlayerDrawsTurn1, SummonedCanAttack bool
}
func DefaultRuleset() Ruleset  // 30, 3, 3, 30, false, false
type Unit struct { Card Card; Stance Stance; SummonedTurn int; Attacked, StanceChanged bool }
type EventType string // "game_start","first_player","draw","turn_start","summon","change_stance",
                      // "attack","damage","destroy","end_battle","end_turn","game_over"
type Event struct {
    Seq int; Turn int; Player PlayerID; Type EventType
    Card *Card            // bài liên quan (draw/summon/destroy/attack)
    Target *Card          // bài bị tấn công
    Amount int            // damage / hp
    Detail string         // ví dụ "direct", "mutual", "deck_out", "hp_zero"
}
type Game struct { /* unexported */ }
func New(r Ruleset, decks [2][]Card, seed int64) (*Game, error)
func (g *Game) Current() PlayerID
func (g *Game) Turn() int
func (g *Game) Winner() (PlayerID, bool)
func (g *Game) Log() []Event   // bản sao
var ErrNotYourTurn, ErrIllegalAction, ErrGameOver, ErrBadDeck error
```
`New`: kiểm `len(deck)==DeckSize` và ATK/DEF trong 0–99 (`ErrBadDeck`); xáo mỗi deck bằng `rand.New(rand.NewPCG(uint64(seed), …))`; tung đồng xu cùng RNG; mỗi người rút `StartHand`; turn=1, `turn_start` cho người đi trước, không rút lượt 1 khi `FirstPlayerDrawsTurn1=false`.

- [ ] **Step 1: Test thất bại** — `testhelp_test.go` có `deckOf(n int, atk, def int) []Card` (ID `c<i>`). Tests:
```go
func TestNewDealsStartingHands(t *testing.T)   // len(hand)==3 cả 2, deck còn 27, HP 30, Turn()==1
func TestNewSameSeedSameGame(t *testing.T)     // 2 game cùng seed → Log() bằng nhau (reflect.DeepEqual)
func TestNewRejectsWrongDeckSize(t *testing.T) // deck 29 lá → errors.Is(err, ErrBadDeck)
func TestNewRejectsStatOutOfRange(t *testing.T)// ATK 100 → ErrBadDeck
func TestFirstPlayerNoDrawTurn1(t *testing.T)  // hand người đi trước vẫn 3; Log có first_player, không có draw ở turn 1 ngoài 6 lá đầu
```
- [ ] **Step 2:** `go test ./internal/engine/` → FAIL (undefined).
- [ ] **Step 3:** Implement theo Interfaces.
- [ ] **Step 4:** `go test ./internal/engine/` → PASS.
- [ ] **Step 5:** Commit `feat(engine): game setup with seeded shuffle and coin toss`.

---

### Task 4: Engine — action, lượt, summon, stance, battle

**Files:**
- Create: `internal/engine/actions.go`, `internal/engine/battle.go`
- Test: `internal/engine/actions_test.go`, `internal/engine/battle_test.go`

**Interfaces — Consumes:** Task 3. **Produces:**
```go
type ActionType string // "summon","change_stance","attack","end_battle","end_turn"
type Action struct {
    ID string; Type ActionType
    HandIdx, FieldIdx, AttackerIdx, TargetIdx int  // -1 khi không dùng
    Direct bool; Stance Stance
}
func (g *Game) LegalActions(p PlayerID) []Action  // nil nếu không phải lượt p hoặc hết ván
func (g *Game) Apply(p PlayerID, actionID string) ([]Event, error)
```
Action ID cố định theo dạng: `summon:<hand>:<attack|defense>`, `stance:<field>`, `attack:<attacker>:<target>`, `attack:<attacker>:direct`, `end_battle`, `end_turn`. Thứ tự trong slice: theo thứ tự này, index tăng dần.

Luật (spec §5): summon 1/lượt, field < MaxField; stance 1/lá/lượt, không cho lá `SummonedTurn==turn`; attack: không ở turn 1, attacker Attack + chưa đánh + (`SummonedCanAttack` hoặc `SummonedTurn<turn`), battle chưa khóa; đối thủ có field → chỉ target, không direct. `end_turn` luôn hợp lệ: khóa battle, chuyển lượt, turn++, reset cờ, rút 1 (deck rỗng → `game_over` `deck_out`, người không rút được thua). HP ≤ 0 sau damage → `game_over` `hp_zero`. Battle resolution theo bảng spec §5 (mutual khi cả 2 Attack và ATK bằng nhau; `diff>0` đối thủ mất HP + defender bị phá kể cả Defense; `diff<0` người tấn công mất HP, attacker bị phá chỉ khi defender Attack). Field là slice: lá bị phá bị xóa và index phía sau dồn lên.

- [ ] **Step 1: Test thất bại** — dùng helper `setup(t) *Game` + hàm test-only `g.forceState(...)` (trong `_test.go` qua `export_test.go`) để đặt tay/field/turn. Tests:
```go
TestTurn1NoAttackActions            // turn 1 sau khi summon: không có ID nào bắt đầu "attack:"
TestSummonOncePerTurn               // sau summon:0:attack, không còn ID "summon:"
TestSummonBlockedWhenFieldFull      // field 3 lá → không có "summon:"
TestSummonedCannotAttackSameTurn    // turn 3, summon rồi: không có "attack:<idx của lá mới>:"
TestSummonedCannotChangeStance
TestStanceOncePerCard
TestDirectAttackOnlyWhenFieldEmpty  // đối thủ có 1 lá → không có ":direct"
TestDirectAttackDamage              // ATK 7 → HP đối thủ 23
TestAttackVsAttackWin               // 7 vs 5 → HP 28, defender ở discard, field đối thủ rỗng
TestAttackVsAttackMutual            // 5 vs 5 → cả 2 discard, HP không đổi
TestAttackVsAttackLose              // 3 vs 6 → người tấn công HP 27, attacker bị phá
TestAttackVsDefenseLose             // 3 vs DEF 6 → HP 27, attacker còn trên field, Attacked=true
TestAttackVsDefenseWinPierces       // 7 vs DEF 4 → HP đối thủ 27, defender bị phá
TestAttackVsDefenseEqual            // 5 vs DEF 5 → không gì đổi
TestEndTurnAlwaysLegal              // ngay cả khi chưa end_battle
TestDeckOutLoses                    // deck đối thủ rỗng, end_turn → Winner()==người hiện tại
TestHPZeroEndsGame
TestApplyRejectsUnknownID           // "attack:9:direct" → ErrIllegalAction, Log không đổi
TestApplyWrongPlayer                // ErrNotYourTurn
TestApplyAfterGameOver              // ErrGameOver; LegalActions == nil
TestStaleActionIDRejected           // Apply("summon:0:attack") 2 lần → lần 2 ErrIllegalAction (Review Focus 1)
```
- [ ] **Step 2:** `go test ./internal/engine/` → FAIL.
- [ ] **Step 3:** Implement. `Apply` tìm ID trong `LegalActions(p)`; không thấy → lỗi, không đổi state.
- [ ] **Step 4:** `go test ./internal/engine/ -race` → PASS.
- [ ] **Step 5:** Commit `feat(engine): actions, turn flow and battle resolution`.

---

### Task 5: Engine — góc nhìn người chơi

**Files:**
- Create: `internal/engine/view.go`
- Test: `internal/engine/view_test.go`

**Interfaces — Produces:**
```go
type SideView struct {
    HP, DeckCount, HandCount int
    Field []Unit; Discard []Card
    Hand []Card     // chỉ có ở phía của chính viewer; phía đối thủ = nil
}
type PlayerView struct {
    You PlayerID; Turn int; Current PlayerID; BattleLocked bool
    Me, Opponent SideView
    Over bool; Winner *PlayerID
}
func (g *Game) View(p PlayerID) PlayerView
func ViewEvents(evts []Event, viewer PlayerID) []Event // event "draw" của người kia: Card=nil
```

- [ ] **Step 1: Test thất bại**
```go
TestViewHidesOpponentHand    // View(1).Opponent.Hand == nil, HandCount == 3
TestViewEventsHidesOpponentDraw // mọi event draw có Player!=viewer có Card==nil; của viewer giữ Card
TestViewNoLeakJSON           // json.Marshal(View(1)) và json.Marshal(ViewEvents(Log(),1)) không chứa Name của bất kỳ lá nào trên tay người 0 (đặt tên duy nhất "SECRET-<i>") (Review Focus 5)
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement (trả bản sao, không chia sẻ slice nội bộ). **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(engine): per-player views with hidden information`.

---

### Task 6: Nạp bài và deck từ YAML

**Files:**
- Create: `internal/cards/cards.go`, `data/cards/basic.yaml`, `data/decks/balanced.yaml`, `data/decks/aggro.yaml`
- Test: `internal/cards/cards_test.go`, `internal/cards/testdata/…`

**Interfaces — Produces:**
```go
type Deck struct { Name string; Cards []engine.Card }
func LoadPool(dir string) (map[string]engine.Card, error)            // mọi *.yaml trong dir
func LoadDecks(dir string, pool map[string]engine.Card) (map[string]Deck, error) // key = tên file không đuôi
```
Định dạng:
```yaml
# data/cards/basic.yaml
- id: goblin_scout
  name: Goblin Scout
  atk: 2
  def: 1
# data/decks/balanced.yaml
name: Balanced
cards:
  - { id: goblin_scout, count: 2 }
```
`basic.yaml` = 20 lá của `DefaultCardPool` cũ (commit `ce18e64`, `internal/data/card.go`), id dạng snake_case. Hai deck mỗi deck đúng 30 lá.

- [ ] **Step 1: Test thất bại**
```go
TestLoadPoolOK                // testdata 2 lá → map 2 phần tử, đúng ATK/DEF
TestLoadPoolDuplicateID       // lỗi chứa "duplicate"
TestLoadPoolStatOutOfRange    // atk 100 → lỗi chứa id lá
TestLoadDeckUnknownCard       // lỗi chứa id không tồn tại
TestLoadDeckWrongSize         // tổng count 29 → lỗi chứa "30"
TestShippedDataLoads          // LoadPool("../../data/cards") + LoadDecks("../../data/decks") không lỗi, có "balanced" và "aggro"
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement + viết data. **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(cards): YAML card pool and decks`.

---

### Task 7: Match — điều phối 1 ván

**Files:**
- Create: `internal/match/match.go`
- Test: `internal/match/match_test.go`

**Interfaces — Consumes:** engine (Task 3–5). **Produces:**
```go
type Entry struct { engine.Event; Reason string `json:"reason,omitempty"` }
type TurnInfo struct {
    View engine.PlayerView; Legal []engine.Action
    NewEvents []Entry   // đã lọc theo seat, từ lần WaitForTurn trước của seat đó
    Status string       // "your_turn" | "still_waiting" | "game_over"
}
type Update struct {
    Kind string          // "entries" | "agent" | "agent_status"
    Entries []Entry      // chưa lọc; server tự lọc theo seat human
    Agent json.RawMessage
}
type Match struct { ID string; Human, Agent engine.PlayerID; RunDir string /* … */ }
func New(id string, g *engine.Game, human engine.PlayerID, runDir string) (*Match, error) // tạo RunDir, mở log.jsonl
func (m *Match) Play(p engine.PlayerID, actionID, reason string) ([]Entry, error)
func (m *Match) WaitForTurn(ctx context.Context, p engine.PlayerID, maxWait time.Duration) (TurnInfo, error)
func (m *Match) History(p engine.PlayerID, sinceTurn int) []Entry  // đã lọc
func (m *Match) View(p engine.PlayerID) (engine.PlayerView, []engine.Action)
func (m *Match) Subscribe() (ch <-chan Update, cancel func(), backlog []Update) // backlog = mọi Update đã phát
func (m *Match) PublishAgent(kind string, payload any)  // kind "agent" hoặc "agent_status"
func (m *Match) OnGameOver(fn func())                   // gọi 1 lần khi engine báo hết ván
```
Mutex bảo vệ game; `Play` ghi từng Entry (chưa lọc) thành 1 dòng JSON vào `RunDir/log.jsonl`; `WaitForTurn` trả `still_waiting` khi quá `maxWait`.

- [ ] **Step 1: Test thất bại**
```go
TestPlayAppendsLog            // sau 1 Play, log.jsonl có ≥1 dòng, dòng cuối có reason
TestWaitForTurnWakesOnEndTurn // goroutine WaitForTurn(agent) block; human Play("end_turn") → Status "your_turn", NewEvents có end_turn
TestWaitForTurnTimeout        // maxWait 50ms → "still_waiting"
TestWaitForTurnGameOver       // ván kết thúc khi đang chờ → "game_over"
TestNewEventsFilteredForAgent // NewEvents không có Card ở event draw của human
TestConcurrentPlayOnlyOnce    // 2 goroutine cùng Play("summon:0:attack") → đúng 1 thành công (Review Focus 1)
TestSubscribeBacklog          // subscribe sau 2 Play → backlog có đủ entries
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** `go test ./internal/match/ -race` → PASS.
- [ ] **Step 5:** Commit `feat(match): match coordinator with turn waiting and log`.

---

### Task 8: HTTP server, WebSocket, UI HTML

**Files:**
- Create: `internal/server/server.go`, `internal/server/ws.go`, `web/embed.go` (`package web`, `//go:embed index.html app.js style.css`), `web/index.html`, `web/app.js`, `web/style.css`
- Modify: `cmd/arena/main.go`
- Test: `internal/server/server_test.go`

**Interfaces — Consumes:** cards (Task 6), match (Task 7). Agent launcher là interface để Task 10 cắm vào:
```go
type AgentLauncher interface {
    Start(m *match.Match) error     // spawn agent cho ván
    Restart(m *match.Match) error   // resume session
}
func New(cfg Config, pool map[string]engine.Card, decks map[string]cards.Deck, launcher AgentLauncher) *Server
type Config struct { RunsDir string; MCPHandler http.Handler /* Task 9 gắn ở /mcp/ */ }
func (s *Server) Handler() http.Handler
func (s *Server) Match(id string) *match.Match  // Task 9 dùng
```
Routes:
- `GET /` → file tĩnh từ `web`.
- `GET /api/decks` → `[{"key":"balanced","name":"Balanced"}]`.
- `POST /api/matches` body `{"human_deck":"balanced","agent_deck":"aggro"}` → `{"id":"<yyyymmdd-hhmmss>"}`; seed = time; human = seat 0; gọi `launcher.Start`. Chỉ 1 ván chạy cùng lúc: ván cũ còn chạy → 409.
- `GET /ws/matches/{id}` (WebSocket). Server → client: khi kết nối gửi `{"type":"snapshot","view":…,"legal":[…],"entries":[…lọc theo human…],"agent":[…backlog agent…],"agent_status":…}`; sau mỗi Update gửi `{"type":"entries",…}` + `{"type":"state","view","legal"}`, `{"type":"agent","item":…}`, `{"type":"agent_status",…}`. Client → server: `{"type":"play","action_id":"…"}`, `{"type":"restart_agent"}`. Play lỗi → `{"type":"error","message":…}` rồi gửi lại `state`.

UI (spec §8): màn hình chọn 2 deck + nút "Bắt đầu đấu với Claude"; bàn đấu (HP/deck/tay đối thủ, 3 ô field mỗi bên, tay mình); nút action sinh từ `legal` (chọn lá tay/field rồi chọn action có ID khớp — UI không tự tính luật); panel phải: stream agent (thinking chữ nghiêng mờ, text thường, tool_use dạng `play(attack:0:1) — "<reason>"`), trạng thái agent + nút restart khi `stopped`; log ván bên dưới. Tự kết nối lại WS khi mất kết nối.

`cmd/arena/main.go` flags: `-addr 127.0.0.1:8080`, `-data data`, `-agent-dir agent`, `-runs runs`, `-claude claude`, `-model sonnet`, `-effort medium`. Task này dùng launcher no-op.

- [ ] **Step 1: Test thất bại** (httptest + `websocket.Dial`, launcher giả ghi lại lời gọi)
```go
TestDecksEndpoint
TestCreateMatchStartsAgent       // launcher.Start được gọi 1 lần
TestCreateMatchConflict          // tạo 2 ván liên tiếp → 409
TestWSSnapshotOnConnect          // message đầu type=snapshot, view.me.hand 3 lá
TestWSPlayUpdatesState           // gửi play end_turn (nếu human đi trước) hoặc chờ; nhận type=state mới
TestWSIllegalPlayReturnsError    // action_id "xxx" → type=error rồi type=state
TestWSReconnectGetsBacklog       // PublishAgent 2 lần, kết nối WS mới → snapshot.agent có 2 phần tử (Review Focus 3)
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement server + UI. **Step 4:** PASS; chạy `go run ./cmd/arena`, mở `http://127.0.0.1:8080`, tạo ván, bấm vài nước tay → bàn cập nhật.
- [ ] **Step 5:** Commit `feat(server): HTTP/WebSocket server and HTML UI`.

---

### Task 9: MCP server cho agent

**Files:**
- Create: `internal/mcp/tools.go`
- Test: `internal/mcp/tools_test.go`

**Interfaces — Consumes:** `Server.Match(id)`, match API (Task 7). **Produces:**
```go
type Lessons interface { Read() (string, error); Write(matchID, text string) error } // Task 11
func Handler(lookup func(matchID string) *match.Match, lessons Lessons) http.Handler
// mount ở /mcp/{matchID}; server name "cardfight"
```
Tools (tên đúng như sau, prefix trong Claude thành `mcp__cardfight__<tên>`):
| Tool | Input | Output |
|---|---|---|
| `wait_for_my_turn` | — | `TurnInfo` của seat agent, `maxWait` 45s |
| `get_state` | — | `{view, legal}` |
| `legal_actions` | — | `[Action]` |
| `play` | `{action_id string, reason string}` | entries mới đã lọc; lỗi → `IsError` + text `"<lỗi>. Legal: <id,id,…>"` |
| `get_history` | `{since_turn int}` | `[]Entry` đã lọc |
| `submit_lessons` | `{text string}` | `"saved"`; lỗi nếu ván chưa kết thúc hoặc > 1500 từ (`strings.Fields`) |

- [ ] **Step 1: Test thất bại** — dùng `mcp.NewInMemoryTransports()` của go-sdk, client gọi tool:
```go
TestToolsListed                 // đủ 6 tên
TestPlayNotYourTurn             // IsError, text chứa "Legal:" (Review Focus 2)
TestPlayAfterGameOver           // IsError, state không đổi
TestPlayValid                   // trả entries, có reason
TestNoLeakAcrossTools           // hand người = lá tên "SECRET-*"; output JSON của wait_for_my_turn, get_state, get_history, play lỗi không chứa "SECRET-" (Review Focus 5)
TestSubmitLessonsBeforeGameOver // IsError
TestSubmitLessonsTooLong        // 1501 từ → IsError
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement; gắn vào `cmd/arena/main.go` qua `Config.MCPHandler`. **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(mcp): game tools for the agent`.

---

### Task 10: Agent launcher — workdir, spawn, stream

Dùng cờ đã xác nhận ở `docs/notes/claude-cli-spike.md`; nếu note khác plan, note thắng.

**Files:**
- Create: `internal/agent/workdir.go`, `internal/agent/stream.go`, `internal/agent/launcher.go`, `internal/agent/claude.md.tmpl`, `agent/strategy.md`, `agent/lessons.md` (rỗng, có tiêu đề)
- Test: `internal/agent/workdir_test.go`, `internal/agent/stream_test.go`, `internal/agent/launcher_test.go`

**Interfaces — Consumes:** `server.AgentLauncher`, `match.Match.PublishAgent`, `match.OnGameOver`. **Produces:**
```go
type Config struct { ClaudeBin, Model, Effort, AgentDir, ServerURL string }
func PrepareWorkdir(cfg Config, m *match.Match) (dir string, err error)
    // dir = <RunDir>/agent; viết CLAUDE.md (template + strategy.md + lessons.md) và .mcp.json trỏ ServerURL+"/mcp/"+m.ID
func BuildArgs(cfg Config, prompt, resumeSession string) []string
type StreamItem struct { Kind, Text, Tool string; Input json.RawMessage; SessionID string }
    // Kind: "thinking"|"text"|"tool_use"|"tool_result"|"result"|"init"
func ParseLine(line []byte) ([]StreamItem, error)
type Launcher struct { /* cfg, sessions map[matchID]string */ }
func NewLauncher(cfg Config) *Launcher   // implement server.AgentLauncher
```
- `BuildArgs` theo note spike; tối thiểu: `-p <prompt> --output-format stream-json --verbose --model <Model> --effort <Effort> --tools "" --strict-mcp-config --mcp-config .mcp.json --allowedTools mcp__cardfight__*` (+ cờ bật thinking/cô lập settings từ spike); có `resumeSession` → thêm `--resume <id>`.
- Spawn với `cmd.Dir = workdir`, env thêm `MCP_TOOL_TIMEOUT` theo spike; stdout từng dòng → `agent-stream.jsonl` + `ParseLine` → `PublishAgent("agent", item)`; lưu `SessionID` từ item `init`. Trạng thái qua `PublishAgent("agent_status", {"state":"running|stopped|done","exit_code":n,"stderr_tail":"…"})`.
- Prompt bắt đầu: `Bạn là người chơi <seat>. Gọi wait_for_my_turn và chơi tới hết ván.`
- `claude.md.tmpl` gồm: vai trò; luật đầy đủ (spec §5, có các flag đã chốt); định dạng Action ID (Task 4); vòng lặp: `wait_for_my_turn` → nếu `still_waiting` gọi lại → nếu `your_turn` chọn action từ `legal`, `play` kèm `reason` 1 câu → lặp tới `game_over`; nhắc `get_history` khi cần nhớ lại; phần `## Chiến thuật` = strategy.md; `## Bài học từ các ván trước` = lessons.md.
- `agent/strategy.md`: mẹo nền tự viết từ luật (giữ field đầy, Defense cho lá DEF cao khi đối thủ mạnh hơn, không tấn công khi thua chỉ số, đếm deck để tránh deck-out, tính sát thương xuyên Defense…).

- [ ] **Step 1: Test thất bại**
```go
TestPrepareWorkdirFiles       // có CLAUDE.md chứa nội dung strategy + lessons, .mcp.json có URL /mcp/<id>; không có log.jsonl trong dir (Global: agent workdir sạch)
TestBuildArgsNoBuiltinTools   // chứa "--tools", "" liền kề; chứa "--strict-mcp-config"; không chứa "--bare"
TestBuildArgsResume           // resume "abc" → có "--resume","abc"
TestParseLineFixture          // đọc testdata/stream-sample.jsonl: có ≥1 item "init" với SessionID != "", ≥1 "tool_use" Tool=="mcp__cardfight__ping"; nếu spike thấy thinking → ≥1 "thinking"
TestLauncherReportsStop       // ClaudeBin = binary test giả (go build từ testdata/fakeclaude) in 1 dòng init rồi exit 3 → nhận agent_status stopped, exit_code 3 (Review Focus 4)
TestLauncherRestartUsesResume // sau stop, Restart → fakeclaude nhận "--resume <session đã lưu>"
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement; thay launcher no-op trong `main.go`. **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(agent): spawn Claude CLI per match and stream to UI`.

---

### Task 11: Review sau ván và lessons

**Files:**
- Create: `internal/agent/lessons.go`
- Modify: `internal/agent/launcher.go` (đăng ký `m.OnGameOver`)
- Test: `internal/agent/lessons_test.go`

**Interfaces — Produces:** `type FileLessons struct{ Dir string }` implement `mcp.Lessons`: `Read` đọc `<Dir>/lessons.md`; `Write` copy bản cũ sang `<Dir>/lessons.history/<matchID>.md` rồi ghi đè.

Khi ván kết thúc: launcher chờ process chơi thoát (hoặc kill sau 30s), rồi spawn `--resume <session>` với prompt review: `Ván đã kết thúc, bạn <thắng|thua> (<lý do>). Gọi get_history, rút ra bài học, rồi gọi submit_lessons với bản lessons HỢP NHẤT MỚI (viết lại toàn bộ, tối đa 1500 từ) gồm bài học cũ còn đúng + bài học mới. Lessons hiện tại:\n<lessons>`. Stream lên panel như lúc chơi; xong → `agent_status` `done`.

- [ ] **Step 1: Test thất bại**
```go
TestLessonsWriteBacksUp   // Write("m1","new") → lessons.md=="new", lessons.history/m1.md == nội dung cũ
TestLessonsReadMissing    // file chưa có → "" không lỗi
TestReviewSpawnedOnGameOver // fakeclaude; kết thúc ván → lần spawn thứ 2 có "--resume" và prompt chứa "submit_lessons"
```
- [ ] **Step 2:** FAIL. **Step 3:** Implement; gắn `FileLessons{Dir: agentDir}` vào MCP handler. **Step 4:** PASS.
- [ ] **Step 5:** Commit `feat(agent): post-game review writes consolidated lessons`.

---

### Task 12: Chạy thật một ván + tài liệu

**Files:**
- Modify: `README.md` (cách chạy, yêu cầu `claude` đã đăng nhập), `docs/HowToPlay.md` (luật v2), xóa `docs/TECHNICAL_OVERVIEW.md` cũ hoặc viết lại ngắn theo kiến trúc mới.

- [ ] **Step 1:** `go test ./... -race` → PASS toàn bộ.
- [ ] **Step 2:** `go run ./cmd/arena`; mở UI; tạo ván `balanced` vs `aggro`; chơi tới hết ván. Xác nhận: panel hiện thinking/text/tool call real time; mỗi nước của agent có reason; agent không đi nước sai; reload trang giữa ván vẫn đủ state + stream; sau ván `agent/lessons.md` được cập nhật và có bản cũ trong `lessons.history/`.
- [ ] **Step 3:** Thử kill process `claude` giữa ván (Task Manager) → UI báo `stopped`; bấm restart → agent chơi tiếp.
- [ ] **Step 4:** Ghi kết quả (đạt/không + vấn đề thấy được) vào cuối `docs/notes/claude-cli-spike.md` mục "E2E 1"; vấn đề chưa sửa → thêm vào `TODO.md`.
- [ ] **Step 5:** Commit `docs: v2 run instructions and rules`.
