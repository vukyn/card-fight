-- Gleaning / Mót Lúa (EFX-092). Kích hoạt: three monsters from the own graveyard shuffled into the deck
-- (three public steps, grave_to_deck in a cast), then draw 2. Castable only with 3+ monsters there,
-- copies counted (each grave_cards entry carries the count of its id).
-- Each step lists what is still in the graveyard, so a card already shuffled in is not offered again.
local PICKS = 3
local MAX_OPTIONS = 16

function can_cast(ctx)
  local total = 0
  for _, card in ipairs(ctx.grave_cards{}) do
    total = total + card.count
  end
  return total >= PICKS
end

function on_cast(ctx)
  ctx.offer{ step = "pick:1" }
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(ctx.grave_cards{}) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if not card then return end
  ctx.grave_to_deck(card)
  local n = tonumber(ctx.step:match("^pick:(%d)$")) or PICKS
  if n < PICKS and #ctx.grave_cards{} > 0 then
    ctx.offer{ step = "pick:" .. (n + 1) }
  else
    ctx.draw(ctx.owner, 2)
  end
end
