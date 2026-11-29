-- Blood Resurrection / Huyết Tế Hồi Sinh (instant spell, EFX-055 card 6). Cast in Main 1 only: Triệu hồi ĐB
-- one monster from your graveyard for 5 HP, then optionally a second for another 5 HP; the Battle phase
-- is lost for the turn (ctx.skip_battle). The gate needs HP above 5, a free slot and a revivable monster
-- (grave_cards{} minus no_special_summon), so it is never cast for nothing. The graveyard and the free
-- slots are public, so every step is a public decision: card1 (no skip, the gate guarantees it), then
-- place1:<id>; card2 (+ skip) only while HP stays above 5, a slot is free and a monster remains, then place2:<id>.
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

function on_cast(ctx)
  ctx.skip_battle()
  ctx.offer{ step = "card1" }
end

function choice_options(ctx)
  local free = ctx.free_slots(ctx.owner)
  if #free == 0 then return {} end
  local options = {}
  if ctx.step == "card1" or ctx.step == "card2" then
    local limit = MAX_OPTIONS
    if ctx.step == "card2" then limit = MAX_OPTIONS - 1 end
    for _, card in ipairs(revivable(ctx)) do
      if #options >= limit then break end
      options[#options + 1] = { id = card.id, label = card.name }
    end
    if ctx.step == "card2" then options[#options + 1] = { id = "skip", label = "Bỏ qua" } end
    return options
  end
  for _, slot in ipairs(free) do
    options[#options + 1] = { id = "attack:" .. slot, label = "Tấn công, ô " .. (slot + 1) }
    options[#options + 1] = { id = "defense:" .. slot, label = "Phòng thủ, ô " .. (slot + 1) }
  end
  return options
end

function on_choice(ctx, id)
  if ctx.step == "card1" then
    ctx.offer{ step = "place1:" .. id }
    return
  end
  if ctx.step == "card2" then
    if id ~= "skip" then ctx.offer{ step = "place2:" .. id } end
    return
  end
  local order, card = ctx.step:match("^place(%d):(.+)$")
  local stance, slot = id:match("^(%a+):(%d+)$")
  ctx.pay_hp(COST)
  ctx.summon_card("grave", card, tonumber(slot), stance)
  if order == "1" and ctx.owner_hp() > COST and #ctx.free_slots(ctx.owner) > 0 and #revivable(ctx) > 0 then
    ctx.offer{ step = "card2" }
  end
end
