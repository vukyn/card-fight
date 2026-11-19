# Card Fight — Phase trong lượt: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Engine có 5 phase tường minh (`draw → main1 → battle → main2 → end`), luật bỏ bài ở End phase khi tay > 5, luật quái đã tấn công không đổi stance; agent, UI và tài liệu theo luật mới.

**Architecture:** `Game` giữ field `phase`. Một hàm `enterPhase` là nơi duy nhất đổi phase và phát `phase_end`/`phase_start` (điểm gắn hiệu ứng sau này), rồi chạy phần tự động của phase (Draw rút bài, End chuyển lượt khi tay ≤ `MaxHand`). `LegalActions` rẽ nhánh theo phase. Mỗi action người chơi phát event của chính nó **trước** các event phase, để `match.Play` tiếp tục gắn `reason` vào event đầu tiên mà không phải sửa.

**Tech Stack:** Go 1.27.4 stdlib, vanilla JS (`web/`), `text/template` prompt agent.

**Spec:** `docs/superpowers/specs/2026-11-19-turn-phases-design.md` (đã duyệt). Đọc cùng plan này.

## Global Constraints

- Mọi action đi qua `engine.Apply`; UI và MCP không tự tính luật phase, chỉ đọc `LegalActions` / `view.phase`.
- Không thêm hiệu ứng lá bài, không thêm hook đăng ký (spec mục 2 "Không làm").
- Không tương thích ngược với `runs/*/log.jsonl` cũ.
- Giữ nguyên luật battle (`battle.go`), summon 1 lần/lượt, field tối đa 3.
- `Ruleset.MaxHand`: `DefaultRuleset()` = `5`; `0` = không giới hạn.
- Event `discard` công khai cho cả hai phía; lá rút của đối thủ vẫn ẩn.
- Commit trên branch `feat/turn-phases`, không bao giờ trên `main` (platform: commit qua PR). Message kết thúc bằng `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- `go test ./... -race` xanh sau mỗi task.

## Review Focus

1. **Vòng lặp tự chơi gặp End phase bỏ bài.** Helper test chỉ gọi `end_turn` (ví dụ `finish` ở `internal/server/server_test.go:139`) sẽ lỗi khi tay lên 6 vì ở End phase chỉ còn `discard:*`. Kỳ vọng: helper chơi `discard:0` khi có, ván vẫn kết thúc bằng deck-out. → Task 3 Step 6.
2. **Agent kẹt ở End phase.** `wait_for_my_turn` phải trả `your_turn` với `legal` chỉ gồm `discard:*`. → Task 3 Step 7.
3. **Deck-out ở Draw phase.** Người thắng là đối thủ của người rút hụt, và không có event nào sau `game_over` (không `phase_start(main1)`). → Task 1 Step 1 (`TestDeckOutAtDrawPhase`).
4. **Action ID cũ sau khi đổi phase.** `attack:0:direct` chơi sau `end_battle` phải bị từ chối với `ErrIllegalAction`, state không đổi. → Task 1 Step 1 (`TestAttackRejectedAfterEndBattle`).
5. **Lộ thông tin qua event mới.** Event phase không mang `Card`; `discard` mang lá và cả hai phía thấy; `draw` của đối thủ vẫn bị ẩn. → Task 3 Step 1 (`TestViewEventsDiscardPublic`).

---

### Task 0: Branch + commit spec

- [ ] **Step 1:** `git checkout -b feat/turn-phases` từ `main` mới nhất (`git pull --ff-only` trước).
- [ ] **Step 2:** Commit spec và plan:

```bash
git add docs/superpowers/specs/2026-11-19-turn-phases-design.md docs/superpowers/plans/2026-11-19-turn-phases.md
git commit -m "docs: spec + plan for turn phases"
```

---

### Task 1: Phase state machine (draw → main1 → battle → main2 → end)

Chưa có luật bỏ bài (End luôn chuyển lượt ngay) và chưa có luật stance mới — hai thứ đó ở Task 2, 3.

**Files:**
- Modify: `internal/engine/types.go`, `internal/engine/game.go`, `internal/engine/actions.go`, `internal/engine/view.go`
- Create: `internal/engine/phase.go` (hằng `Phase`, `enterPhase`, `passTurn`, phần tự động của Draw/End)
- Modify tests: `internal/engine/export_test.go` (`forceState`), `internal/engine/battle_test.go` (`duel`), `internal/engine/actions_test.go`, `internal/engine/game_test.go`, `internal/engine/view_test.go`
- Create test: `internal/engine/phase_test.go`

**Interfaces:**
- Produces:
  - `type Phase string`; `PhaseDraw = "draw"`, `PhaseMain1 = "main1"`, `PhaseBattle = "battle"`, `PhaseMain2 = "main2"`, `PhaseEnd = "end"`.
  - `EvPhaseStart = "phase_start"`, `EvPhaseEnd = "phase_end"` (tên phase ở `Event.Detail`, `Player` = người đang có lượt, `Card` = nil), `EvToBattle = "to_battle"`. Giữ `EvEndBattle`, `EvEndTurn`, `EvTurnStart`.
  - `ActToBattle ActionType = "to_battle"`, action ID `"to_battle"`.
  - `func (g *Game) Phase() Phase`.
  - `PlayerView.Phase Phase \`json:"phase"\`` thay cho `BattleLocked` (xóa field `battle_locked`).
  - Field `Game.phase Phase` thay `battleLocked`. `phase == ""` chỉ trong lúc chuyển lượt / trước khi ván bắt đầu.
  - `func (g *Game) enterPhase(next Phase)` — nếu `g.phase != ""` thì emit `phase_end(g.phase)`; đặt `g.phase = next`; emit `phase_start(next)`; chạy phần tự động: `draw` → `drawPhase()`, `end` → `endPhase()`.
  - `func (g *Game) drawPhase()` — reset `summoned`, `Attacked`, `StanceChanged` trên field người hiện tại; rút 1 lá trừ khi `turn == 1 && !rules.FirstPlayerDrawsTurn1`; deck rỗng → `gameOver(other(current), "deck_out")` và return (không chuyển phase); ngược lại `enterPhase(PhaseMain1)`.
  - `func (g *Game) endPhase()` — Task 1: luôn `passTurn()`. (Task 3 thêm điều kiện tay.)
  - `func (g *Game) passTurn()` — emit `phase_end(end)`; `g.phase = ""`; `current = other(current)`; `turn++`; emit `turn_start`; `enterPhase(PhaseDraw)`.
  - Test helper `forceState(cur, turn)` đặt `g.phase = PhaseMain1`; thêm `func (g *Game) forcePhase(ph Phase)`.

- [ ] **Step 1: Viết test fail** trong `internal/engine/phase_test.go` (dùng `setup`, `mustApply`, `hasPrefixID` có sẵn):
  - `TestNewStartsInMain1WithTurnStart`: `newDefault(t,1)`; `g.Phase() == PhaseMain1`; log chứa theo thứ tự `turn_start` → `phase_start(draw)` → `phase_end(draw)` → `phase_start(main1)` (lọc theo `Type`/`Detail`, bỏ qua các `draw` của bài khởi đầu).
  - `TestTurn1HasNoToBattle`: `newDefault`; `!hasPrefixID(g, cur, "to_battle")`; `hasPrefixID(g, cur, "end_turn")`.
  - `TestPhaseFlowFullTurn`: `setup` (turn 3, main1); hand 1 lá; legal main1 = `summon:0:attack, summon:0:defense, to_battle, end_turn` (không `attack:`, không `end_battle`); `to_battle` → phase `battle`, legal không có `summon:`/`stance:`, có `end_battle`, `end_turn`; `end_battle` → phase `main2`, có `summon:`, không `attack:`, không `to_battle`, không `end_battle`.
  - `TestActionEventComesFirst`: mỗi `mustApply` của `to_battle`, `end_battle`, `end_turn` trả events với `evts[0].Type` lần lượt `to_battle`, `end_battle`, `end_turn`.
  - `TestEndTurnEventOrder`: từ main2, `end_turn` trả chuỗi Type/Detail đúng: `end_turn`, `phase_end main2`, `phase_start end`, `phase_end end`, `turn_start`, `phase_start draw`, `draw`, `phase_end draw`, `phase_start main1`; `g.Current()` đổi, `g.Turn()` tăng 1.
  - `TestEndTurnFromMain1SkipsBattle`: `end_turn` ở main1 không emit `phase_start battle`/`main2`.
  - `TestAttackRejectedAfterEndBattle`: field 1 quái Attack (`unit(10,10,StanceAttack,1)`), field đối thủ trống; `to_battle`, `end_battle`; `g.Apply(0,"attack:0:direct")` → `errors.Is(err, ErrIllegalAction)`, `g.hp[1] == 30`.
  - `TestDeckOutAtDrawPhase`: `setup`; `g.decks[1] = nil`; `end_turn` → `Winner() == (0, true)`; event cuối là `game_over` detail `deck_out`; không có `phase_start main1` sau `game_over`.
- [ ] **Step 2:** `go test ./internal/engine/ -run 'Phase|Turn1HasNo|ActionEventComesFirst|EndTurn|AttackRejectedAfterEndBattle|DeckOutAtDrawPhase'` → FAIL (chưa có `Phase`, `to_battle`).
- [ ] **Step 3: Cài đặt** theo khối Interfaces:
  - `New`: sau khi chia bài, emit `turn_start` rồi `enterPhase(PhaseDraw)` (thay đoạn `EvTurnStart` + `FirstPlayerDrawsTurn1` ở `game.go:60-63`).
  - `LegalActions` (`actions.go:34`): rẽ nhánh `switch g.phase`. `main1`/`main2`: summon + stance (logic hiện có) + ở `main1` thêm `to_battle` khi `g.turn > 1`; `battle`: attack (logic hiện có, bỏ điều kiện `g.turn > 1 && !g.battleLocked`) + `end_battle`; ba phase này đều thêm `end_turn` cuối cùng. `draw`/`end`/`""`: nil. Thứ tự ID trong một phase giữ như hiện nay (summon → stance → to_battle/attack → end_battle → end_turn).
  - `Apply`: `ActToBattle` → emit `to_battle` rồi `enterPhase(PhaseBattle)`; `ActEndBattle` → emit `end_battle` rồi `enterPhase(PhaseMain2)`; `ActEndTurn` → emit `end_turn` rồi `enterPhase(PhaseEnd)`. Xóa hàm `endTurn` cũ (`actions.go:130-145`).
  - `View` (`view.go:46`): `Phase: g.phase`.
  - `battle_test.go` `duel`: sau `forceState` gọi `g.forcePhase(PhaseBattle)`.
- [ ] **Step 4: Sửa test cũ** cho luật phase: `TestLegalActionsOrder` (`actions_test.go:175`) → kỳ vọng main1 `["summon:0:attack","summon:0:defense","stance:0","to_battle","end_turn"]`; `TestEndBattleLocksAttacks` → thay bằng test trong Step 1; `TestTurn1NoAttackActions`, `TestSummonedCannotAttackSameTurn`, `TestSummonedCanAttackTwoTurnsLater`: chơi `to_battle` trước khi kiểm tra `attack:`; `TestEndTurnResetsFlagsAndDraws`, `TestDeckOutLoses`: giữ ý nghĩa, sửa event kỳ vọng; `view_test.go`: `battle_locked` → `phase`.
- [ ] **Step 5:** `go test ./internal/engine/ -race` → PASS. Rồi `go test ./... -race` → PASS (match/mcp/server chưa gặp bỏ bài vì chưa có luật tay).
- [ ] **Step 6: Commit** `feat(engine): explicit turn phases`.

---

### Task 2: Quái đã tấn công không đổi stance

**Files:**
- Modify: `internal/engine/actions.go` (vòng `stance:*`, `actions.go:48-55`)
- Test: `internal/engine/actions_test.go`

**Interfaces:**
- Consumes: Task 1 (`to_battle`, `end_battle`, `forcePhase`).

- [ ] **Step 1: Viết test fail:**
  - `TestAttackedCannotChangeStanceInMain2`: field P0 `unit(10,10,StanceAttack,1)`, field P1 trống; `to_battle`, `attack:0:direct`, `end_battle`; `!hasPrefixID(g,0,"stance:0")`.
  - `TestAttackedTargetCanChangeStance`: field P0 1 quái Attack ATK 5; field P1 1 quái Defense DEF 10 (sống sót); P0 `to_battle`, `attack:0:0`, `end_turn`; tới lượt P1 (`forcePhase` không cần — đi qua `end_turn`) → `hasPrefixID(g,1,"stance:0")`. Trong cùng lượt bị đánh, quái P1 không thuộc người đang có lượt nên chỉ kiểm tra ở lượt P1; kèm assert `Attacked == false` sau Draw phase của P1.
  - `TestUnattackedCanChangeStanceInMain2`: field P0 1 quái Attack không tấn công; `to_battle`, `end_battle`; `hasPrefixID(g,0,"stance:0")`.
- [ ] **Step 2:** `go test ./internal/engine/ -run 'Stance'` → `TestAttackedCannotChangeStanceInMain2` FAIL.
- [ ] **Step 3:** Thêm `u.Attacked` vào điều kiện `continue` của vòng stance.
- [ ] **Step 4:** Tạm gỡ điều kiện vừa thêm → test Step 1 fail; khôi phục → `go test ./... -race` PASS.
- [ ] **Step 5: Commit** `feat(engine): attacked units cannot change stance`.

---

### Task 3: End phase — giới hạn tay `MaxHand`

**Files:**
- Modify: `internal/engine/types.go` (`Ruleset.MaxHand int \`json:"max_hand"\``, `DefaultRuleset` → `MaxHand: 5`, `EvDiscard = "discard"`), `internal/engine/phase.go` (`endPhase`), `internal/engine/actions.go` (`ActDiscard`, `LegalActions` ở `end`, `Apply`), `internal/engine/view.go` (không cần đổi nếu `ViewEvents` chỉ ẩn `EvDraw` — thêm test để khóa)
- Modify tests: `internal/server/server_test.go` (`finish`), các helper tương tự ở `internal/match/match_test.go` / `internal/mcpserver/tools_test.go` nếu có vòng `end_turn` dài
- Test: `internal/engine/phase_test.go`, `internal/engine/view_test.go`, `internal/mcpserver/tools_test.go`

**Interfaces:**
- Consumes: Task 1 (`enterPhase`, `passTurn`, `endPhase`).
- Produces:
  - `ActDiscard ActionType = "discard"`; ID `discard:<handIdx>`, dùng `Action.HandIdx`.
  - `func (g *Game) mustDiscard() bool` — `g.rules.MaxHand > 0 && len(g.hands[g.current]) > g.rules.MaxHand`.
  - Event `discard`: `Player` = người bỏ, `Card` = lá bỏ, không ghi hand index.

- [ ] **Step 1: Viết test fail:**
  - `TestEndPhaseDiscardDownToFive`: `setup`; P0 hand = 7 lá (`deckOf(7,1,1)`); `end_turn` → `g.Phase() == PhaseEnd`, `g.Current() == 0`; legal = đúng `discard:0..discard:6` (không `end_turn`); `discard:0` → vẫn End, legal `discard:0..5`; `discard:0` → events kết thúc bằng `phase_start main1` của P1, `g.Current() == 1`; `len(g.discard[0]) == 2`, `len(g.hands[0]) == 5`; `evts[0].Type == "discard"` ở cả hai lần.
  - `TestEndPhaseNoDiscardAtFive`: hand 5 → `end_turn` chuyển lượt ngay, không event `discard`.
  - `TestMaxHandZeroMeansNoLimit`: ruleset `MaxHand: 0`, hand 9 → `end_turn` chuyển lượt ngay.
  - `TestViewEventsDiscardPublic` (`view_test.go`): sau một lần bỏ bài của P0, `ViewEvents(log, 1)` giữ `Card` của event `discard`; event `draw` của P0 bị xóa `Card`; mọi event `phase_*` có `Card == nil`.
  - `TestLongGameReachesDeckOut`: `newDefault`; lặp tối đa 200 lần: nếu legal có `discard:0` thì chơi nó, ngược lại `end_turn`; kết thúc với `Winner()` over và detail `deck_out`; tay không bao giờ > 5 lúc bắt đầu Main 1.
- [ ] **Step 2:** `go test ./internal/engine/ -run 'Discard|NoLimit|LongGame|DiscardPublic'` → FAIL.
- [ ] **Step 3: Cài đặt:** `endPhase` → `if g.mustDiscard() { return }; g.passTurn()`. `LegalActions` ở `PhaseEnd`: nếu `mustDiscard()` thì `discard:<i>` cho mọi i theo thứ tự tay, ngược lại nil. `Apply` `ActDiscard`: bỏ lá khỏi tay (cách cắt slice như summon, `actions.go:105`), thêm vào `g.discard[p]`, emit `discard`, rồi `g.endPhase()`.
- [ ] **Step 4:** Tạm đổi `mustDiscard` luôn trả `false` → `TestEndPhaseDiscardDownToFive` fail; khôi phục → engine PASS.
- [ ] **Step 5:** `go test ./... -race` → ghi lại test nào hỏng (dự kiến `finish` ở `internal/server/server_test.go:139` và vòng `end_turn` dài khác).
- [ ] **Step 6:** Sửa helper: `finish` (và helper tương tự) chơi `discard:0` khi nó có trong legal của người hiện tại, ngược lại `end_turn`. Lấy legal qua API match sẵn có, không tự tính luật.
- [ ] **Step 7:** Thêm `TestWaitReturnsYourTurnDuringDiscard` ở `internal/mcpserver/tools_test.go`: dựng match có agent ở End phase cần bỏ bài (đưa tay agent lên 6 bằng chuỗi `end_turn` hai phía, như các test hiện có dùng `mustPlay`), gọi `wait_for_my_turn` → `status == "your_turn"`, mọi `legal` có prefix `discard:`; `play` `discard:0` với reason → OK.
- [ ] **Step 8:** `go test ./... -race` → PASS.
- [ ] **Step 9: Commit** `feat(engine): end-phase hand limit (RUL-001)`.

---

### Task 4: Luật cho agent và người chơi

**Files:**
- Modify: `internal/agent/claude.md.tmpl` (mục luật một lượt và "Định dạng Action ID", dòng 15-44), `agent/strategy.md`, `docs/HowToPlay.md` (mục "Một lượt", bỏ dòng "Giới hạn tay 5 chưa được thực thi"), `TODO.md`, `CLAUDE.md` (repo)
- Test: `internal/agent/*_test.go` có test render template — chạy lại

**Interfaces:**
- Consumes: action ID `to_battle`, `end_battle`, `end_turn`, `discard:<hand>`, phase `draw|main1|battle|main2|end`, field `view.phase`.

- [ ] **Step 1:** `claude.md.tmpl`: thay khối luật lượt bằng bảng 5 phase của spec mục 3 (tiếng Việt, cùng giọng văn); xóa dòng "Không giới hạn số bài trên tay"; thêm luật End phase bắt buộc `discard` tới khi còn 5; thêm luật quái đã tấn công không đổi stance; `view.phase` cho biết phase hiện tại. Mục "Định dạng Action ID" thêm `to_battle`, `discard:<hand>`, sửa nghĩa `end_battle` ("sang Main 2, vẫn summon/đổi stance được"). Câu "Quan trọng" (AGT-001) liệt kê thêm `to_battle` / `discard:…`. Bước 3 của "Vòng lặp": chơi tới khi `end_turn` **và** bỏ bài xong nếu được yêu cầu.
- [ ] **Step 2:** `agent/strategy.md`: thêm 2-3 gạch đầu dòng: summon ở Main 2 sau khi thấy kết quả battle; quái không tấn công thì cân nhắc đổi sang Defense ở Main 2; khi bỏ bài giữ lá ATK/DEF cao nhất.
- [ ] **Step 3:** `docs/HowToPlay.md` mục "Một lượt": viết lại theo spec mục 3; mục "Chơi trong giao diện" thêm nút "Vào battle" và bỏ bài.
- [ ] **Step 4:** `TODO.md`: đóng `RUL-001` (chuyển sang Done, ghi End phase bỏ bài, 2026-11-19); `EFX-001` thêm ghi chú: điểm gắn hiệu ứng là `enterPhase` trong `internal/engine/phase.go`. Theo skill `writing-todo` nếu có quy ước mã.
- [ ] **Step 5:** Repo `CLAUDE.md`: dòng `internal/engine/` trong Layout thêm "phase state machine in phase.go (`enterPhase` is the single phase-transition point)".
- [ ] **Step 6:** `go test ./internal/agent/ -race` → PASS (template vẫn render).
- [ ] **Step 7: Commit** `docs: phase rules for agent and players`.

---

### Task 5: UI phase bar và nút mới

**Files:**
- Modify: `web/index.html` (chỗ đặt thanh phase), `web/app.js` (`render` dòng 177, `label` dòng 197, `renderActions` dòng 208, `addLog` dòng 235), `web/style.css`

**Interfaces:**
- Consumes: `view.phase`, action types `to_battle`, `end_battle`, `end_turn`, `discard` (field `hand_idx`), events `to_battle`, `discard`, `phase_start`.

- [ ] **Step 1:** Thanh phase: 5 mục "Draw · Main 1 · Battle · Main 2 · End", đánh dấu `view.phase`; ẩn hoặc mờ khi `view.over`.
- [ ] **Step 2:** `label`: `to_battle` → "Vào battle", `discard` → "Bỏ lá này". `renderActions`: nút cố định lặp `["to_battle","end_battle","end_turn"]`; khi chọn lá trên tay, `picked` gồm cả `discard` có `hand_idx === sel.idx`. Nút chỉ bật khi action có trong `legal`.
- [ ] **Step 3:** `addLog`: `to_battle` → "`${who}` vào battle"; `discard` → "`${who}` bỏ `${e.card.name}`"; `phase_start` → dòng mảnh "— Main 2 —" (class riêng, map tên phase → nhãn như Step 1); `phase_end` → không in dòng. Reason vẫn nối vào dòng của action.
- [ ] **Step 4:** Chạy `make run`, mở http://127.0.0.1:8080 bằng browser tool, chơi tới lượt 3: kiểm tra lượt 1 không có nút "Vào battle" bật; Main 1 → Vào battle → tấn công → Kết thúc battle → Main 2 summon được; ép tay > 5 (end_turn nhiều lượt) → chỉ chọn được lá để bỏ; log hiện phase và reason của Claude. Chụp ảnh màn hình mỗi bước. Dừng server và kill port sau khi xong.
- [ ] **Step 5: Commit** `feat(web): phase bar, battle and discard controls`.

---

### Task 6: Hoàn tất

- [ ] **Step 1:** `go build ./... && go vet ./... && gofmt -l . && go test ./... -race -count=1` → sạch, PASS.
- [ ] **Step 2:** `grep -rn 'battleLocked\|battle_locked\|BattleLocked' --include='*.go' --include='*.js' --include='*.md' . | grep -v docs/superpowers` → không còn kết quả.
- [ ] **Step 3:** Push branch, mở PR về `main` (committer, theo `/pet-commit`). Không merge khi chưa có chủ dự án đồng ý.
