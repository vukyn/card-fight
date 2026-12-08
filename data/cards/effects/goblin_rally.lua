-- Goblin Rally (instant spell). Castable only with no monster of yours on the field. Cast: summon
-- up to two Goblin-faction monsters (not a King or a Queen) from the deck, in defense, one per
-- private step (pick:1, then pick:2); each step may be skipped. The engine asks for each one's
-- slot (owner decision 2026-11-30, WEB-023).
-- The deck cannot be listed, only probed per id in a private step, so the ids live here; a test
-- pins the list to every Goblin-faction monster of the pool except King and Queen.
-- A step opens whenever a slot is free, even with no Goblin left in the deck (then only Bỏ qua),
-- so opening it tells the opponent nothing about the deck.
local GOBLINS = {
  { id = "goblin_scout", name = "Goblin Scout" },
  { id = "goblin_warrior", name = "Goblin Warrior" },
  { id = "goblin_elder", name = "Goblin Elder" },
  { id = "baby_goblin", name = "Baby Goblin" },
  { id = "goblin_drummer", name = "Goblin Drummer" },
  { id = "goblin_shaman", name = "Goblin Shaman" },
}

function can_cast(ctx)
  return #ctx.own_field() == 0
end

function on_cast(ctx)
  ctx.offer{ step = "pick:1", private = true }
end

function choice_options(ctx)
  -- Free slots are public, so dropping the step on a full field tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local options = {}
  for _, goblin in ipairs(GOBLINS) do
    if ctx.has_card("deck", goblin.id) then
      options[#options + 1] = { id = goblin.id, label = goblin.name, label_en = goblin.name, card = goblin.id }
    end
  end
  options[#options + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return options
end

function on_choice(ctx, id)
  if id == "skip" then return end
  -- The placement is queued first, so it lands before pick:2 opens (and pick:2 sees the slot taken).
  ctx.summon_card("deck", id, { stance = "defense" })
  if ctx.step == "pick:1" then
    ctx.offer{ step = "pick:2", private = true }
  end
end
