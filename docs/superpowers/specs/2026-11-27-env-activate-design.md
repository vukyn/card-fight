# Activated environments, and Goblin Village (EFX-044)

Status: approved by the owner 2026-11-27 ("làm cả lá").

## Intent

An environment spell is passive data today (`environment: {atk, faction?}`, no script). Làng goblin
(`EFX-033`): "Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế
1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ." needs an environment with a once-per-turn
activated ability. This change adds it **and ships the card**.

## Goals

1. **Data.** An environment may carry `effects: {script, list: [{trigger: per_turn, text}]}` (only the
   `per_turn` trigger). With effects, `environment` is optional and `environment.atk` optional
   (1-9 when present); without effects the old rule stays (`environment: {atk}` required).
2. **Engine.** Legal action `activate:env` (type `activate`): only the env's owner, own Main 1 / Main 2,
   no decision open or queued, the env has a `per_turn` effect with a loaded script, not used this turn,
   and the optional `can_activate` gate open. Once per turn: a per-player mark, reset at the owner's
   turn start, and cleared when the environment zone gets a new card (replace) or empties (destroy).
   Events: `activate` (`zone: env`) then `effect` (`detail` `per_turn`). `on_activate` runs with
   `ctx.trigger == "per_turn"` and no source unit (slot -1): unit-only calls (`add_atk`,
   `grant_extra_attack`, `end_attacks`, `sacrifice_self`, `add_counter`) fail as they do for a
   missing unit. Decisions it offers have the environment card as their source.
3. **Lua API v17.** `ctx.destroy_spell(player, zone)` is also allowed in `on_choice` of a decision a
   `per_turn` effect offered (the engine enforces it too). Guard tests for the hooks that still refuse.
4. **UI.** Your environment zone is a cursor stop while `activate:env` is legal; its menu has
   "Kích hoạt" (Enter / click). The env view carries whether it was used this turn
   (`SideView.env_activated`, omitted when false) so the UI can dim it. The agent sees `activate:env`
   in `legal`; the prompt gets one line.
5. **Card Goblin Village** (`goblin_village`, no 35, `name_vi` "Làng Goblin", spell environment,
   rarity epic, `faction: goblin`, no ATK bonus, `per_turn` text = the card text above, script
   `goblin_village.lua`, printings `normal`, `foil`, no image yet):
   - Gate (`can_activate`): a free own slot, or (an own Goblin-faction unit and at least one spell
     on the opponent's side). It cannot read the hand (hidden), like Wolf Pup.
   - Step 1, public: `summon` "Triệu hồi Goblin từ tay" (only while a slot is free), `destroy`
     "Hiến tế Goblin, phá Phép/Bẫy" (only while an own Goblin and an opponent spell exist), `skip`.
   - Summon branch: Goblin Queen's private steps (hand Goblin excluding Goblin King / Goblin Queen,
     then slot, then stance), opening even with no Goblin in hand (then only `Bỏ qua`).
   - Destroy branch: a public step choosing an own Goblin-faction unit to sacrifice (`ctx.sacrifice`,
     tokens never: faction ""), then a public step choosing one of the opponent's spells
     (`ctx.destroy_spell`, labels as Gust's). Re-check both lists at each step; an empty list drops it.
6. Docs: `docs/HowToPlay.md` + `HowToPlayDialog` (activated environments, the card), `CLAUDE.md`,
   `docs/TECHNICAL_OVERVIEW.md` (v17), `TODO.md` closes `EFX-044` and marks Làng goblin shipped in
   `EFX-033`, `docs/decisions.md`.

## Non-goals

- Activated abilities on equips. Art for the card (owner draws it; prompt given in chat).

## Approaches

- **Chosen:** reuse `per_turn` / `on_activate` / `can_activate` and the activation flow, with the
  environment zone as the source. One activation model for monsters and environments.
- A new trigger id for environments: rejected, the text keyword is the same "Mỗi lượt" and the hooks
  already key on the trigger.

## Left to the builder

- Mark storage, view field placement, test names; how the decision source is rendered when it is an
  environment (it is public).
