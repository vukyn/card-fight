# A per-turn time limit for the agent (`AGT-006`)

## Intent

Spec §9 of the arena design (`2026-11-18-agent-arena-design.md`) asks for a per-turn agent
timeout that is configurable and unlimited by default. Today only "unlimited" exists. A slow or
stuck agent can hold the human for as long as it likes; the human seat already times out after
45 s per decision (`EFX-040`).

## Owner decisions (2026-11-30)

1. **On timeout the server plays for the agent**, the way it does for the human:
   - an open decision for the agent gets `timeoutAnswer` (`skip`, else the first option);
   - otherwise, in the agent's own turn, it gets `end_turn`.

   The reason logged is `timeout`. The agent process keeps running; a late `play` from it gets
   the usual error plus the legal list.
2. **The clock counts the whole turn from its start.** It does not reset on each action.

## Behaviour

- **Configuration.** The flag `-agent-turn-timeout` (a `time.Duration`) is passed through
  `server.Config.AgentTurnTimeout` to each match via `(*match.Match).SetAgentTurnTimeout(d)`,
  called right after `match.New`. **`0` is the default and means unlimited**: no timer is ever
  armed, and behaviour is exactly as today. A negative value is refused at startup (exit code 2,
  like a bad `-addr`).
- **The turn clock.** When a turn of the agent's seat starts (the turn number changes and the
  current player is the agent), the match records `deadline = now + d` for that turn and arms a
  timer.
- **On expiry** (under the match lock; the turn must still be that same turn and the game not
  over):
  - if the agent has an open decision, answer it with `timeoutAnswer`;
  - else, if `end_turn` is legal for the agent, play `end_turn`;
  - else (the human has an open decision inside the agent's turn, e.g. a trap window), mark the
    turn **expired** and do nothing now.

  Every auto-play goes through the normal `Apply` path with reason `timeout` (logged,
  replayable).
- **Expired turn.** After every play, if the current turn is expired and the agent is now the
  one to act, the match plays for it at once, with the same rules. This repeats until the turn
  ends or the agent no longer has to act. So a decision the agent must answer later in an expired
  turn (a placement step, a chain window) is also auto-answered, and the turn always ends.
- **Agent decisions in the human's turn** (trap, chain and battle-destroy windows): *builder
  call, see below.* Each one gets the same limit `d`, counted from the moment it opens. On expiry
  it gets `timeoutAnswer`. Without this, a stuck agent would freeze the human's turn, which the
  per-turn clock alone never reaches.
- **Disarm.** Game over, closing the match, the turn changing and the decision closing each
  disarm the timer.
- **The agent's prompt** states the limit when it is set: "Each of your turns has N seconds; when
  time runs out the server ends your turn (or skips the open decision)". It says nothing when the
  limit is 0.
- **No UI change.** The human sees the auto-play as a normal log entry with reason `timeout`.

## Builder calls (owner may overrule)

- The per-decision limit in the human's turn reuses the same `d`.
- No countdown is shown in the UI for the agent.
- A negative flag value stops startup.

## Guards

- `internal/match`, with the fake clock the decision timer already uses:
  - expiry in the agent's turn plays `end_turn`;
  - expiry with an open agent decision answers it;
  - the clock does not reset on actions;
  - an expired turn whose human window closes later auto-plays at once;
  - an agent decision in the human's turn times out;
  - `0` arms nothing;
  - game over and a new turn disarm.
- `cmd/arena`: the flag parses, a negative value exits 2.
- `internal/agent`: the prompt states the limit only when set.
