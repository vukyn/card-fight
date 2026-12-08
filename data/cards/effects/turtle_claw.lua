-- Turtle Claw / Móng Thần Kim Quy (EFX-092). Kích hoạt: the Divine Crossbow from the own graveyard to
-- the hand, taken at once with no step; with none there, one Lac Hong monster from the graveyard
-- instead (a public step, no skip). Castable only while one of the two can be taken.
local CROSSBOW = "divine_crossbow"
local CROSSBOW_FILTER = { kind = "spell", name = "Divine Crossbow" }
local LAC_HONG = { faction = "lac_hong" }
local MAX_OPTIONS = 16

local function crossbow_in_grave(ctx)
  return #ctx.grave_cards(CROSSBOW_FILTER) > 0
end

function can_cast(ctx)
  return crossbow_in_grave(ctx) or #ctx.grave_cards(LAC_HONG) > 0
end

function on_cast(ctx)
  if crossbow_in_grave(ctx) then
    ctx.grave_to_hand(CROSSBOW)
  else
    ctx.offer{ step = "monster" }
  end
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(ctx.grave_cards(LAC_HONG)) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.grave_to_hand(card) end
end
