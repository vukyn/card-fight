-- Blood Resurrection / Huyết Tế Hồi Sinh (instant spell, EFX-055 card 6). Cast in Main 1 only: Triệu hồi ĐB
-- one monster from your graveyard for 5 HP, then optionally a second for another 5 HP; the Battle phase
-- is lost for the turn (ctx.skip_battle, in the `cost` hook, RUL-018: paid before the link, so a negated cast
-- still loses it). The gate needs HP above 5, a free slot and a revivable monster
-- (grave_cards{} minus no_special_summon), so it is never cast for nothing. The graveyard is public, so
-- every step is a public decision: card1 (no skip, the gate guarantees it), then card2 (+ skip) only while
-- HP stays above 5, a slot is free and a monster remains. Each pick pays 5 HP, then the engine asks for
-- the slot and the stance (WEB-023); card2 opens after the first monster has landed.
local COST = 5
local MAX_OPTIONS = 16 -- the engine's option limit; card2 also holds Bỏ qua

local function revivable(ctx)
  local out = {}
  for _, card in ipairs(ctx.grave_cards{}) do
    if not card.no_special_summon then out[#out + 1] = card end
  end
  return out
end

function can_cast(ctx)
  return ctx.phase() == "main1" and ctx.owner_hp() > COST and #ctx.own_field() < ctx.max_field() and #revivable(ctx) > 0
end

function cost(ctx)
  ctx.skip_battle()
end

function on_cast(ctx)
  ctx.offer{ step = "card1" }
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local cards = revivable(ctx)
  if #cards == 0 then return {} end
  local options = {}
  local limit = MAX_OPTIONS
  if ctx.step == "card2" then limit = MAX_OPTIONS - 1 end
  for _, card in ipairs(cards) do
    if #options >= limit then break end
    options[#options + 1] = { id = card.id, label = card.name, label_en = card.name, card = card.id }
  end
  if ctx.step == "card2" then options[#options + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" } end
  return options
end

function on_choice(ctx, id)
  if id == "skip" then return end
  ctx.pay_hp(COST)
  ctx.summon_card("grave", id)
  -- Queued after the placement, so it opens once the first monster has landed; its options then
  -- re-check the free slots and what is left to revive.
  if ctx.step == "card1" and ctx.owner_hp() > COST then
    ctx.offer{ step = "card2" }
  end
end
