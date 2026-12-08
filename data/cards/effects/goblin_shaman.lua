-- Goblin Shaman / Goblin Pháp Sư (BAS 25, Phe Goblin, CRD-037). Mỗi lượt: sacrifice this card, then
-- Special Summon up to 2 Goblin monsters (not Goblin King, Goblin Queen or Goblin Shaman: two Shamans
-- would loop) from the own graveyard in Defense. Activatable only with such a monster there, so the
-- sacrifice is never wasted (the Shaman's own slot frees when it goes). The graveyard is public: two
-- public steps, the first without skip, the second (only while a revivable Goblin and a free slot
-- remain) with skip. The engine asks for the slot (WEB-023); two copies of one id may both come back.
local EXCLUDED = { ["Goblin King"] = true, ["Goblin Queen"] = true, ["Goblin Shaman"] = true }
local MAX_OPTIONS = 15

local function revivable(ctx)
  local out = {}
  for _, card in ipairs(ctx.grave_cards{ faction = "goblin" }) do
    if not EXCLUDED[card.name] and not card.no_special_summon then out[#out + 1] = card end
  end
  return out
end

function can_activate(ctx)
  return #revivable(ctx) > 0
end

function on_activate(ctx)
  ctx.sacrifice_self()
  ctx.offer{ step = "first" }
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local out = {}
  for _, card in ipairs(revivable(ctx)) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  if ctx.step == "second" and #out > 0 then
    out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if not card then return end
  ctx.summon_card("grave", card, { stance = "defense" })
  if ctx.step == "first" then
    ctx.offer{ step = "second" }
  end
end
