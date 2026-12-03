# Ally-destroyed trigger Implementation Plan

**Spec:** `docs/superpowers/specs/2026-12-03-ally-destroyed-design.md`

1. `internal/cards`: `TriggerAllyDestroyed` (engine + cards), `Triggers`, `continuousTriggers`, continuous-only check,
   keyword `ally_destroyed` (+ GLOSSARY). Tests first.
2. `internal/engine`: counter kind `tribulation`; `AllyDestroyedEffects{OnAllyDestroyed(api, owner, card, zone, destroyed AttackSide)}`;
   `raiseAllyDestroyed` from `destroy`; `EvRetire`; `EffectAPI.Retire()`. Tests first (fake effects).
3. `internal/effects`: hook `on_ally_destroyed`, `Runner.OnAllyDestroyed`, `ctx.event.destroyed`, `ctx.retire`, v56. Tests first.
4. Card data, script, art; card tests (counting, threshold, no destroy event, non-Tây Du ignored, sacrifice ignored).
5. UI (`retire` log line and flight, keyword fixture, HowToPlay), agent prompt, mcpserver view test, docs (mechanics,
   lua-api, TODO, decisions, register, faction doc), golden + pins.
