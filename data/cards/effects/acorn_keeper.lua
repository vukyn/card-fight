-- Acorn Keeper / Sóc Giữ Hạt (EFX-092). Bị phá: another Forest monster (never an Acorn Keeper) from the
-- own graveyard to the hand. A public step with no skip; an empty list drops the offer.
local SELF = "acorn_keeper"
local MAX_OPTIONS = 16

local function others(ctx)
  local list = {}
  for _, card in ipairs(ctx.grave_cards{ faction = "forest" }) do
    if card.id ~= SELF then list[#list + 1] = card end
  end
  return list
end

function on_destroyed(ctx)
  if #others(ctx) > 0 then ctx.offer{ step = "card" } end
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(others(ctx)) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.grave_to_hand(card) end
end
